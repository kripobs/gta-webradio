package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	host := flag.String("host", "0.0.0.0", "host to bind")
	port := flag.String("port", "8080", "port to listen on")
	dir := flag.String("dir", "./packs", "directory containing .pak files")
	legacyDir := flag.String("legacy-dir", "", "directory containing legacy GTA radio audio files")
	content := flag.String("content", "select", "content mode: all, none, select, music, talk, podcast, news")
	defaultVal := flag.String("default", "select", "default for ads/news/dj/talk/jingles: select, true, or false")
	ads := flag.String("ads", "", "adverts: true, false, or select (empty=use --default)")
	news := flag.String("news", "", "news blocks: true, false, or select (empty=use --default)")
	dj := flag.String("dj", "", "DJ talk: true, false, or select (empty=use --default)")
	talk := flag.String("talk", "", "talk shows: true, false, or select (empty=use --default)")
	jingles := flag.String("jingles", "", "jingles/idents: true, false, or select (empty=use --default)")
	seek := flag.String("seek", "", "seekbar: true, false, or select (empty=use --default)")
	ui := flag.String("ui", "classic", "ui mode: classic, wheel, or select")
	password := flag.String("password", "", "Optionales Passwort für HTTP Basic Auth (leer = kein Passwort)")
	cacheDir := flag.String("cache-dir", "./cache_low", "Verzeichnis für Low-Bitrate-Transcoder-Cache")
	lowBitrate := flag.String("low-bitrate", "48", "Low-Bitrate für Musik & Talkshows (kbps)")
	lowVoiceBitrate := flag.String("low-voice-bitrate", "24", "Low-Bitrate für Sprache & Mono (kbps)")
	prewarm := flag.Bool("prewarm", false, "Alle Audio-Dateien vorab in den Low-Bitrate-Cache encodieren und beenden")
	workers := flag.Int("workers", runtime.NumCPU(), "Anzahl paralleler Worker für --prewarm")
	flag.Parse()
	interactive := len(os.Args) == 1
	if *prewarm || strings.HasPrefix(strings.ToLower(filepath.Base(os.Args[0])), "prewarm") {
		runPrewarm(*dir, *legacyDir, *cacheDir, *lowBitrate, *lowVoiceBitrate, *workers, interactive)
		return
	}
	if *ads == "" { *ads = *defaultVal }
	if *news == "" { *news = *defaultVal }
	if *dj == "" { *dj = *defaultVal }
	if *talk == "" { *talk = *defaultVal }
	if *jingles == "" { *jingles = *defaultVal }
	if *seek == "" { *seek = *defaultVal }

	lib, err := NewLibrary(*dir)
	if err != nil {
		log.Fatalf("load packs: %v", err)
	}
	log.Printf("loaded %d packs from %s (legacy-dir=%s)", len(lib.Packs), *dir, *legacyDir)

	srv := NewServer(lib, *host, *port, *content, *ads, *news, *dj, *talk, *jingles, *seek, *legacyDir, *ui, *password, *cacheDir, *lowBitrate, *lowVoiceBitrate)
	if srv.opusAvailable {
		log.Printf("opus-tools: enc=%s dec=%s", srv.opusEncPath, srv.opusDecPath)
	} else {
		log.Printf("opus-tools: not found — low-bitrate transcoding disabled, falling back to original audio")
	}
	addr := fmt.Sprintf("%s:%s", *host, *port)
	log.Printf("listening on http://%s", addr)
	if err := http.ListenAndServe(addr, srv.Handler()); err != nil {
		log.Fatal(err)
	}
}
