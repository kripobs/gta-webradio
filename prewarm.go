package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

func runPrewarm(dir, legacyDir, cacheDir, lowBitrate, lowVoiceBitrate string, workers int, waitForInput bool) {
	encPath, decPath := lookOpusTools()
	if encPath == "" || decPath == "" {
		fmt.Fprintf(os.Stderr, "FEHLER: opusenc und opusdec (opus-tools) wurden nicht gefunden.\n")
		fmt.Fprintf(os.Stderr, "Bitte opus-tools installieren oder opusenc.exe/opusdec.exe ins aktuelle Verzeichnis legen.\n")
		if waitForInput {
			waitForEnter()
		}
		os.Exit(1)
	}

	// --- Automatische Ordner-Erkennung beim Doppelklick (keine CLI-Args) ---
	interactive := waitForInput && len(os.Args) == 1
	if interactive {
		if dir == "./packs" && !dirExists(dir) {
			for _, cand := range []string{"./Pakfiles", "./packs", filepath.Join(exeDir(), "Pakfiles"), filepath.Join(exeDir(), "packs")} {
				if dirExists(cand) {
					dir = cand
					break
				}
			}
		}
		if legacyDir == "" {
			for _, cand := range []string{"./legacy_radio", "./Legacy", "./legacy", filepath.Join(exeDir(), "legacy_radio"), filepath.Join(exeDir(), "Legacy"), filepath.Join(exeDir(), "legacy")} {
				if dirExists(cand) {
					legacyDir = cand
					break
				}
			}
		}
		if cacheDir == "./cache_low" && dir != "" && dirExists(dir) {
			cacheDir = filepath.Join(filepath.Dir(dir), "cache_low")
		}
	}

	srv := &Server{
		opusEncPath:     encPath,
		opusDecPath:     decPath,
		opusAvailable:   true,
		LowBitrate:      lowBitrate,
		LowVoiceBitrate: lowVoiceBitrate,
		CacheDir:        cacheDir,
	}

	if err := os.MkdirAll(cacheDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "FEHLER: cache-dir anlegen: %v\n", err)
		if waitForInput {
			waitForEnter()
		}
		os.Exit(1)
	}

	type job struct {
		desc string
		run  func() (string, int64, error)
	}

	var jobs []job

	// Packs
	lib, err := NewLibrary(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "FEHLER: packs laden: %v\n", err)
		if waitForInput {
			waitForEnter()
		}
		os.Exit(1)
	}
	var legacyFileCount int
	for _, p := range lib.Packs {
		packName := filepath.Base(p.Path)
		for key, fe := range p.Files {
			if strings.HasPrefix(strings.ToLower(key), "logos/") {
				continue
			}
			pp, kk := p, key
			ffe := fe
			jobs = append(jobs, job{
				desc: fmt.Sprintf("%s -> %s", packName, kk),
				run: func() (string, int64, error) {
					cachePath := filepath.Join(cacheDir, packName, kk+".opus")
					if info, err := os.Stat(cachePath); err == nil && !info.IsDir() && info.Size() > 0 {
						return cachePath, 0, nil // already cached
					}
					f, err := os.Open(pp.Path)
					if err != nil {
						return "", 0, err
					}
					defer f.Close()
					sr := io.NewSectionReader(f, ffe.Offset, ffe.Length)
					mono, _ := isOpusMono(sr)

					rate := srv.LowVoiceBitrate
					profile := "--downmix-mono --speech"
					if !mono && !isVoiceClip(kk) {
						rate = srv.LowBitrate
						profile = "--music"
					}
					outPath, err := srv.transcodeToCache(pp, ffe, cachePath, rate, profile)
					if err != nil {
						return "", 0, err
					}
					info, err := os.Stat(outPath)
					if err != nil {
						return outPath, 0, nil
					}
					return outPath, info.Size(), nil
				},
			})
		}
	}

	// Legacy
	var legacyFiles []LegacyFile
	if legacyDir != "" {
		legacyFiles = ScanLegacyDirectory(legacyDir)
		legacyFileCount = len(legacyFiles)
		for _, lf := range legacyFiles {
			lf2 := lf
			jobs = append(jobs, job{
				desc: fmt.Sprintf("legacy -> %s", lf2.RelPath),
				run: func() (string, int64, error) {
					cachePath := filepath.Join(cacheDir, "legacy", lf2.RelPath+".opus")
					if info, err := os.Stat(cachePath); err == nil && !info.IsDir() && info.Size() > 0 {
						return cachePath, 0, nil // already cached
					}
					fullPath := filepath.Join(legacyDir, lf2.RelPath)
					f, err := os.Open(fullPath)
					if err != nil {
						return "", 0, err
					}
					defer f.Close()
					mono, _ := isOpusMonoFile(f)

					rate := srv.LowVoiceBitrate
					profile := "--downmix-mono --speech"
					if !mono && !isVoiceClip(lf2.RelPath) {
						rate = srv.LowBitrate
						profile = "--music"
					}
					outPath, err := srv.transcodeFileToCache(fullPath, cachePath, rate, profile)
					if err != nil {
						return "", 0, err
					}
					info, err := os.Stat(outPath)
					if err != nil {
						return outPath, 0, nil
					}
					return outPath, info.Size(), nil
				},
			})
		}
	}

	total := len(jobs)
	if total == 0 {
		fmt.Println("Keine transkodierbaren Einträge gefunden.")
		if waitForInput {
			waitForEnter()
		}
		return
	}

	binDir := exeDir()
	fmt.Printf("opus-tools: enc=%s dec=%s\n", encPath, decPath)
	fmt.Printf("Packs: %d, Legacy-Dateien: %d, Einträge gesamt: %d, Worker: %d\n",
		len(lib.Packs), legacyFileCount, total, workers)
	if interactive {
		fmt.Printf("Packs-Ordner: %s\n", dir)
		if legacyDir != "" {
			fmt.Printf("Legacy-Ordner: %s\n", legacyDir)
		}
		fmt.Printf("Cache-Ordner: %s\n", cacheDir)
		if binDir != "" {
			fmt.Printf("Executable: %s\n", binDir)
		}
	}
	fmt.Println(strings.Repeat("-", 70))

	done := 0
	encoded := 0
	skipped := 0
	savedMB := float64(0)
	start := time.Now()

	sem := make(chan struct{}, workers)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			_, size, err := j.run()
			mu.Lock()
			done++
			if err != nil {
				fmt.Printf("[%4d/%d] %s (FEHLER: %v)\n", done, total, j.desc, err)
			} else if size == 0 {
				skipped++
				fmt.Printf("[%4d/%d] %s (übersprungen)\n", done, total, j.desc)
			} else {
				encoded++
				savedMB += float64(size) / (1024 * 1024)
				fmt.Printf("[%4d/%d] %s\n", done, total, j.desc)
			}
			mu.Unlock()
		}(j)
	}
	wg.Wait()

	fmt.Println(strings.Repeat("-", 70))
	fmt.Printf("Fertig: %d/%d encodiert, %d übersprungen, ~%.1f MB, %v\n",
		encoded, total, skipped, savedMB, time.Since(start).Round(time.Second))

	if waitForInput {
		waitForEnter()
	}
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func exeDir() string {
	exePath, err := os.Executable()
	if err != nil {
		return ""
	}
	return filepath.Dir(exePath)
}

func waitForEnter() {
	fmt.Print("Drücke Enter zum Beenden... ")
	bufio.NewReader(os.Stdin).ReadString('\n')
}
