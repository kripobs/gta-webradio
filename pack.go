package main

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const headerSize = 32
const magic = "AWCPACK1"

type FileEntry struct {
	Offset int64
	Length int64
}

type Pack struct {
	Path      string
	Version   uint64
	JSON      []byte
	Files     map[string]FileEntry
	Stations  []Station
	News      []NewsBlock
	Podcasts  []Podcast
	Playlists []Playlist
	Game      string
}

type Station struct {
	Name       string   `json:"name"`
	Logo       string   `json:"logo"`
	Songs      []Song   `json:"songs"`
	Jingles    []Item   `json:"jingles"`
	Ads        []Item   `json:"ads"`
	Talk       []Item   `json:"talk"`
	News       bool     `json:"news"`
	Beds       []Item   `json:"beds"`
	Rules      Rules    `json:"rules"`
	Voices     []Item   `json:"voices"`
	Toads      []string `json:"toads"`
	Tonews     []string `json:"tonews"`
	Kind       string   `json:"kind"`
}

type Song struct {
	Key    string  `json:"k"`
	Title  string  `json:"t"`
	Artist string  `json:"a"`
	Dur    float64 `json:"s"`
	Cue    float64 `json:"c"`
	DJ     *DJ     `json:"dj"`
}

type DJ struct {
	Intro []interface{} `json:"i"`
	Outro []interface{} `json:"o"`
}

type Item struct {
	Key   string  `json:"k"`
	Title string  `json:"t"`
	Dur   float64 `json:"s"`
}

type NewsBlock struct {
	Name  string `json:"name"`
	Items []Item `json:"items"`
}

type Podcast struct {
	Name     string `json:"name"`
	Logo     string `json:"logo"`
	Episodes []Item `json:"episodes"`
}

type Playlist struct {
	Name   string `json:"name"`
	Logo   string `json:"logo"`
	Tracks []Item `json:"tracks"`
}

type Rules struct {
	Table map[string][]interface{} `json:"table"`
}

func OpenPack(path string) (*Pack, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := make([]byte, headerSize)
	if _, err := io.ReadFull(f, h); err != nil {
		return nil, err
	}
	if string(h[:8]) != magic {
		return nil, fmt.Errorf("not an AWC pack: %s", path)
	}
	version := binary.LittleEndian.Uint64(h[8:16])
	if version != 1 {
		return nil, fmt.Errorf("unsupported pack version %d", version)
	}
	joff := binary.LittleEndian.Uint64(h[16:24])
	jlen := binary.LittleEndian.Uint64(h[24:32])
	fi, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if int64(joff+jlen) > fi.Size() {
		return nil, errors.New("pack header references bytes beyond EOF")
	}
	jsonBytes := make([]byte, jlen)
	if _, err := f.ReadAt(jsonBytes, int64(joff)); err != nil {
		return nil, err
	}
	var raw struct {
		Stations  []Station         `json:"stations"`
		News      []NewsBlock       `json:"news"`
		Podcasts  []Podcast         `json:"podcasts"`
		Playlists []Playlist        `json:"playlists"`
		Files     map[string][]int64 `json:"files"`
		Game      string            `json:"game"`
	}
	if err := json.Unmarshal(jsonBytes, &raw); err != nil {
		return nil, fmt.Errorf("parse pack json: %w", err)
	}
	p := &Pack{
		Path:      path,
		Version:   version,
		JSON:      jsonBytes,
		Files:     make(map[string]FileEntry),
		Stations:  raw.Stations,
		News:      raw.News,
		Podcasts:  raw.Podcasts,
		Playlists: raw.Playlists,
		Game:      raw.Game,
	}
	for k, v := range raw.Files {
		if len(v) < 2 {
			continue
		}
		p.Files[k] = FileEntry{Offset: v[0], Length: v[1]}
	}
	return p, nil
}

type Library struct {
	Dir    string
	Packs  []*Pack
}

func NewLibrary(dir string) (*Library, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var packs []*Pack
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), "pak") {
			continue
		}
		p, err := OpenPack(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		packs = append(packs, p)
	}
	sort.Slice(packs, func(i, j int) bool { return packs[i].Path < packs[j].Path })
	return &Library{Dir: dir, Packs: packs}, nil
}

func (l *Library) FindEntry(key string) (*Pack, FileEntry, bool) {
	for _, p := range l.Packs {
		if fe, ok := p.Files[key]; ok {
			return p, fe, true
		}
	}
	return nil, FileEntry{}, false
}

func (l *Library) PackByName(name string) *Pack {
	for _, p := range l.Packs {
		if filepath.Base(p.Path) == name {
			return p
		}
	}
	return nil
}
