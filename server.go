package main

import (
	"crypto/subtle"
	"encoding/json"
	"embed"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var zeroTime time.Time

//go:embed web
var webFS embed.FS

type contentElem struct {
	Enabled    bool `json:"enabled"`
	Selectable bool `json:"selectable"`
}

type Server struct {
	Lib         *Library
	Radio       *Radio
	Port        string
	Host        string
	ContentMode string
	Ads         contentElem
	News        contentElem
	DJ          contentElem
	Talk        contentElem
	Jingles     contentElem
	Seek        contentElem
	LegacyDir   string
	UIMode      string
	Password    string
}

func parseElem(s string) contentElem {
	switch s {
	case "true":
		return contentElem{Enabled: true, Selectable: false}
	case "false":
		return contentElem{Enabled: false, Selectable: false}
	default:
		return contentElem{Enabled: true, Selectable: true}
	}
}

func NewServer(lib *Library, host, port, content string, ads, news, dj, talk, jingles, seek, legacyDir, ui, password string) *Server {
	ae, ne, de, te, je, se := parseElem(ads), parseElem(news), parseElem(dj), parseElem(talk), parseElem(jingles), parseElem(seek)
	return &Server{Lib: lib, Radio: NewRadio(lib, ae.Enabled, ne.Enabled, de.Enabled, te.Enabled, je.Enabled, legacyDir), Host: host, Port: port, ContentMode: content, Ads: ae, News: ne, DJ: de, Talk: te, Jingles: je, Seek: se, LegacyDir: legacyDir, UIMode: ui, Password: password}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/packs", s.handlePacks)
	mux.HandleFunc("GET /api/channels", s.handleChannels)
	mux.HandleFunc("GET /api/songs", s.handleSongs)
	mux.HandleFunc("GET /api/channel/{id}/next", s.handleNext)
	mux.HandleFunc("GET /api/settings", s.handleGetSettings)
	mux.HandleFunc("POST /api/settings", s.handlePostSettings)
	mux.HandleFunc("POST /api/independence", s.handleIndependence)
	mux.HandleFunc("GET /stream/{pack}/{key...}", s.handleStream)
	mux.HandleFunc("GET /legacy-stream/{path...}", s.handleLegacyStream)
	mux.HandleFunc("GET /", s.handleIndex)
	mux.HandleFunc("GET /classic", s.handleClassic)
	mux.HandleFunc("GET /wheel", s.handleWheel)
	if s.Password != "" {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, pass, ok := r.BasicAuth()
			if !ok || subtle.ConstantTimeCompare([]byte(pass), []byte(s.Password)) != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="GTA Radio"`)
				http.Error(w, "Unauthorized", http.StatusUnauthorized)
				return
			}
			mux.ServeHTTP(w, r)
		})
	}
	return mux
}

func (s *Server) handlePacks(w http.ResponseWriter, r *http.Request) {
	type packInfo struct {
		Name      string `json:"name"`
		Stations  int    `json:"stations"`
		News      int    `json:"news"`
		Podcasts  int    `json:"podcasts"`
		Playlists int    `json:"playlists"`
	}
	var out []packInfo
	for _, p := range s.Lib.Packs {
		out = append(out, packInfo{
			Name:      filepath.Base(p.Path),
			Stations:  len(p.Stations),
			News:      len(p.News),
			Podcasts:  len(p.Podcasts),
			Playlists: len(p.Playlists),
		})
	}
	w.Header().Set("Content-Type", "application/json")
	jsonEnc(w, out)
}

func (s *Server) handleChannels(w http.ResponseWriter, r *http.Request) {
	chs := s.Radio.ListChannels()
	filtered := []Channel{}
	for _, c := range chs {
		if s.allowedType(c.Type) {
			filtered = append(filtered, c)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	jsonEnc(w, filtered)
}

func (s *Server) handleSongs(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	results := s.Radio.SearchSongs(q)
	if results == nil {
		results = []SearchSong{}
	}
	w.Header().Set("Content-Type", "application/json")
	jsonEnc(w, results)
}

func (s *Server) allowedType(t string) bool {
	filter := s.ContentMode
	if strings.HasPrefix(filter, "select:") {
		filter = strings.TrimPrefix(filter, "select:")
	}
	filter = strings.TrimSpace(filter)
	if filter == "" || filter == "all" || filter == "select" || filter == "legacy" {
		return true
	}
	if filter == "none" {
		return false
	}
	for _, part := range strings.Split(filter, ",") {
		if strings.TrimSpace(part) == t {
			return true
		}
	}
	return false
}

func (s *Server) handleIndependence(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	var tracks []TrackInfo
	if err := json.NewDecoder(r.Body).Decode(&tracks); err != nil {
		// try object with songs
		var obj struct {
			Tracks []TrackInfo `json:"tracks"`
			Songs  []TrackInfo `json:"songs"`
		}
		r.Body.Close()
		// re-read impossible; just respond
		_ = obj
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	SetIndependencePool(tracks)
	w.Header().Set("Content-Type", "application/json")
	jsonEnc(w, map[string]int{"count": len(tracks)})
}

func (s *Server) handleChannel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	parts := strings.SplitN(id, "#", 2)
	if len(parts) != 2 {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	packName, name := parts[0], parts[1]
	p := s.Lib.PackByName(packName)
	if p == nil {
		http.Error(w, "pack not found", http.StatusNotFound)
		return
	}
	for _, st := range p.Stations {
		if st.Name == name {
			w.Header().Set("Content-Type", "application/json")
			jsonEnc(w, st)
			return
		}
	}
	for _, pod := range p.Podcasts {
		if pod.Name == name {
			w.Header().Set("Content-Type", "application/json")
			jsonEnc(w, pod)
			return
		}
	}
	for _, pl := range p.Playlists {
		if pl.Name == name {
			w.Header().Set("Content-Type", "application/json")
			jsonEnc(w, pl)
			return
		}
	}
	for _, nb := range p.News {
		if nb.Name == name {
			w.Header().Set("Content-Type", "application/json")
			jsonEnc(w, nb)
			return
		}
	}
	http.Error(w, "not found", http.StatusNotFound)
}

func (s *Server) handleNext(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	parts := strings.SplitN(id, "#", 2)
	if len(parts) != 2 {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	forceAdvance := r.URL.Query().Get("advance") == "1"
	seg := s.Radio.NextSegment(parts[0], parts[1], forceAdvance)
	w.Header().Set("Content-Type", "application/json")
	jsonEnc(w, seg)
}

func (s *Server) handleStream(w http.ResponseWriter, r *http.Request) {
	packName := r.PathValue("pack")
	key := r.PathValue("key")
	// key may be URL-encoded with slashes; rejoin if multiple segments
	if r.PathValue("key") == "" {
		key = ""
	}
	// reconstruct key from path (strip /stream/{pack}/)
	prefix := "/stream/" + packName + "/"
	if idx := strings.Index(r.URL.Path, prefix); idx >= 0 {
		key = r.URL.Path[idx+len(prefix):]
	}
	key = strings.TrimPrefix(key, "/")
	// Try key as-is first (for packs with underscore keys); if not found and no slash, try t/ prefix
	p := s.Lib.PackByName(packName)
	if p != nil {
		if _, found := p.Files[key]; !found && !strings.Contains(key, "/") {
			key = "t/" + key
		}
	} else if !strings.Contains(key, "/") {
		key = "t/" + key
	}
	// Prefer direct pack lookup
	p = s.Lib.PackByName(packName)
	var fe FileEntry
	var ok bool
	if p != nil {
		if f, found := p.Files[key]; found {
			fe = f
			ok = true
		}
	}
	if !ok {
		p2, fe2, found := s.Lib.FindEntry(key)
		if !found {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		p = p2
		fe = fe2
	}
	f, err := os.Open(p.Path)
	if err != nil {
		http.Error(w, "open failed", http.StatusInternalServerError)
		return
	}
	defer f.Close()
	sr := io.NewSectionReader(f, fe.Offset, fe.Length)
	ct := mime.TypeByExtension(filepath.Ext(key))
	if ct == "" {
		if strings.HasPrefix(key, "logos/") {
			ct = "image/png"
		} else {
			ct = "audio/ogg"
		}
	}
	w.Header().Set("Content-Type", ct)
	http.ServeContent(w, r, filepath.Base(key), zeroTime, sr)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	// Serve /logos/... directly from local filesystem first (so fetch_logos.py works
	// without rebuild and web/logos can stay gitignored), fallback to embedded.
	if strings.HasPrefix(r.URL.Path, "/logos/") {
		rel := strings.TrimPrefix(r.URL.Path, "/logos/")
		clean := filepath.Clean(rel)
		if clean == "." || strings.HasPrefix(clean, "..") || strings.Contains(clean, ".."+string(filepath.Separator)) {
			http.Error(w, "invalid path", http.StatusBadRequest)
			return
		}
		local := filepath.Join("web", "logos", clean)
		if info, err := os.Stat(local); err == nil && !info.IsDir() {
			ct := mime.TypeByExtension(filepath.Ext(local))
			if ct == "" {
				ct = "application/octet-stream"
			}
			w.Header().Set("Content-Type", ct)
			http.ServeFile(w, r, local)
			return
		}
		// fallback to embedded
		sub, err := fs.Sub(webFS, "web")
		if err == nil {
			http.StripPrefix("/", http.FileServer(http.FS(sub))).ServeHTTP(w, r)
			return
		}
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	if r.URL.Path != "/" {
		// serve embedded file
		sub, err := fs.Sub(webFS, "web")
		if err != nil {
			http.Error(w, "embed err", http.StatusInternalServerError)
			return
		}
		http.StripPrefix("/", http.FileServer(http.FS(sub))).ServeHTTP(w, r)
		return
	}
	var data []byte
	var err error
	if s.UIMode == "wheel" {
		data, err = webFS.ReadFile("web/wheel.html")
	} else {
		data, err = webFS.ReadFile("web/index.html")
	}
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}

func (s *Server) handleClassic(w http.ResponseWriter, r *http.Request) {
	if s.UIMode == "select" {
		data, err := webFS.ReadFile("web/index.html")
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(data)
		return
	}
	http.Redirect(w, r, "/", http.StatusFound)
}

func (s *Server) handleWheel(w http.ResponseWriter, r *http.Request) {
	if s.UIMode == "classic" {
		http.Redirect(w, r, "/", http.StatusFound)
		return
	}
	data, err := webFS.ReadFile("web/wheel.html")
	if err != nil {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(data)
}
func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	s.Radio.mu.Lock()
	defer s.Radio.mu.Unlock()
	jsonEnc(w, map[string]interface{}{
		"contentMode":      s.ContentMode,
		"selectableContent": s.ContentMode == "select" || strings.HasPrefix(s.ContentMode, "select:"),
		"ads":         contentElem{Enabled: s.Radio.Ads, Selectable: s.Ads.Selectable},
		"news":        contentElem{Enabled: s.Radio.News, Selectable: s.News.Selectable},
		"dj":          contentElem{Enabled: s.Radio.DJ, Selectable: s.DJ.Selectable},
		"talk":        contentElem{Enabled: s.Radio.Talk, Selectable: s.Talk.Selectable},
		"jingles":     contentElem{Enabled: s.Radio.Jingles, Selectable: s.Jingles.Selectable},
		"seek":        contentElem{Enabled: s.Seek.Enabled, Selectable: s.Seek.Selectable},
		"ui":          s.UIMode,
	})
}

func (s *Server) handlePostSettings(w http.ResponseWriter, r *http.Request) {
	raw := map[string]interface{}{}
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	s.Radio.mu.Lock()
	defer s.Radio.mu.Unlock()
	apply := func(key string, selectable bool, set func(bool)) {
		if !selectable {
			return
		}
		v, ok := raw[key]
		if !ok {
			return
		}
		switch val := v.(type) {
		case bool:
			set(val)
		case map[string]interface{}:
			if b, ok := val["enabled"].(bool); ok {
				set(b)
			}
		}
	}
	apply("ads", s.Ads.Selectable, func(b bool) { s.Radio.Ads = b })
	apply("news", s.News.Selectable, func(b bool) { s.Radio.News = b })
	apply("dj", s.DJ.Selectable, func(b bool) { s.Radio.DJ = b })
	apply("talk", s.Talk.Selectable, func(b bool) { s.Radio.Talk = b })
	apply("jingles", s.Jingles.Selectable, func(b bool) { s.Radio.Jingles = b })
	apply("seek", s.Seek.Selectable, func(b bool) { s.Seek.Enabled = b })
	jsonEnc(w, map[string]interface{}{
		"contentMode":      s.ContentMode,
		"selectableContent": s.ContentMode == "select" || strings.HasPrefix(s.ContentMode, "select:"),
		"ads":         contentElem{Enabled: s.Radio.Ads, Selectable: s.Ads.Selectable},
		"news":        contentElem{Enabled: s.Radio.News, Selectable: s.News.Selectable},
		"dj":          contentElem{Enabled: s.Radio.DJ, Selectable: s.DJ.Selectable},
		"talk":        contentElem{Enabled: s.Radio.Talk, Selectable: s.Talk.Selectable},
		"jingles":     contentElem{Enabled: s.Radio.Jingles, Selectable: s.Jingles.Selectable},
		"seek":        contentElem{Enabled: s.Seek.Enabled, Selectable: s.Seek.Selectable},
	})
}

func (s *Server) handleLegacyStream(w http.ResponseWriter, r *http.Request) {
	if s.LegacyDir == "" {
		http.Error(w, "legacy dir not configured", http.StatusBadRequest)
		return
	}
	path := r.PathValue("path")
	unescaped, err := url.PathUnescape(path)
	if err != nil {
		http.Error(w, "invalid path encoding", http.StatusBadRequest)
		return
	}
	cleanPath := filepath.Clean(unescaped)
	if strings.HasPrefix(cleanPath, "..") || strings.Contains(cleanPath, ".."+string(filepath.Separator)) {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}
	fullPath := filepath.Join(s.LegacyDir, cleanPath)
	info, err := os.Stat(fullPath)
	if err != nil || info.IsDir() {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}
	ct := mime.TypeByExtension(filepath.Ext(fullPath))
	if ct == "" {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	http.ServeFile(w, r, fullPath)
}

func jsonEnc(w http.ResponseWriter, v interface{}) {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.Encode(v)
}
