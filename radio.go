package main

import (
	"hash/fnv"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type TrackInfo struct {
	Key     string  `json:"key"`
	Title   string  `json:"title"`
	Artist  string  `json:"artist"`
	Dur     float64 `json:"dur"`
	Pack    string  `json:"pack"`
	URL     string  `json:"url"`
	Game    string  `json:"game,omitempty"`
	Genre   string  `json:"genre,omitempty"`
	Station string  `json:"station,omitempty"`
}

type DJPoint struct {
	Start float64  `json:"start"`
	End   float64  `json:"end"`
	Keys  []string `json:"keys"`
}

type Segment struct {
	State   string     `json:"state"`
	Type    string     `json:"type"`
	Track   *TrackInfo `json:"track,omitempty"`
	Jingles []TrackInfo `json:"jingles,omitempty"`
	DJIntro []DJPoint  `json:"djIntro,omitempty"`
	DJOutro []DJPoint  `json:"djOutro,omitempty"`
	Offset  float64    `json:"offset,omitempty"`
	Upcoming []TrackInfo `json:"upcoming,omitempty"`
}

const (
	genreRock     = "Rock, Metal & Punk"
	genrePop      = "Pop, 80s & Wave"
	genreHipHop   = "Hip-Hop, Rap & R&B"
	genreElectronic = "Electronic, Dance & Club"
	genreFunk     = "Funk, Soul, Disco & Jazz"
	genreReggae   = "Reggae & Dancehall"
	genreLatin    = "Latin & World"
	genreCountry  = "Country & Blues"
	genreTalk     = "Talk & Podcasts"
)

var genreGroups = []struct {
	name string
	kws  []string
}{
	{genreRock, []string{"v-rock", "vrock", "k-dst", "kdst", "radio x", "radiox", "liberty rock", "libertyrock", "lchc", "libertycityhardcore", "los santos rock", "lossantosrockradio", "channel x", "channelx", "vinewood boulevard", "vinewoodboulevard", "radio broker", "wildstyle", "wllc", "the zone", "if99", "independence fm", "liberty fm", "rockstar radio", "rockstarradio"}},
	{genrePop, []string{"flash fm", "flashfm", "emotion 98.3", "emotion983", "wave 103", "wave103", "lips 106", "lips106", "vice city fm", "vicecityfm", "non-stop-pop", "nonstopop", "flashback", "fresh fm", "freshfm"}},
	{genreHipHop, []string{"game radio", "gameradio", "playback fm", "playbackfm", "radio los santos", "radiolossantos", "the beat", "beat1027", "the classics", "classics1041", "the vibe", "vibe988", "west coast classics", "vice city rap", "vicecityrap", "honey fm", "honeyfm", "dopealicious"}},
	{genreElectronic, []string{"msx", "rise fm", "risefm", "sf-ur", "sfur", "electro-choc", "electrochoc", "the journey", "thejourney", "soulwax", "flylo", "circoloco", "clubmixes", "the vault", "bodega", "dj stevie j", "djstevie j"}},
	{genreFunk, []string{"fever 105", "fever105", "paradise fm", "paradisefm", "double clef", "doubleclef", "bounce fm", "bouncefm", "master sounds", "mastersounds", "k109", "jazz nation", "jazznation", "space 103.2", "space1032", "the lowdown", "thelowdown", "worldwide fm", "worldwidefm", "leonida", "symphony fm", "symphonyfm", "kaleidoscope", "liberty soul", "libertysoul"}},
	{genreReggae, []string{"k-jah", "kjah", "tuff gong", "tuffgong", "massive b", "massiveb", "ramjam", "the blue ark", "theblueark", "afrobank"}},
	{genreLatin, []string{"radio espantoso", "radioespantoso", "radio del mundo", "radiodelmundo", "san juan sounds", "east los fm", "eastlosfm", "radio la ola", "radiotaola", "cocoteo"}},
	{genreCountry, []string{"k-rose", "krose", "rebel radio", "rebelradio", "back country radio", "backcountryradio", "gloriana blues", "glorianablues", "thrillbilly"}},
}

// detectGenre maps a station name/kind to one of the 9 genre categories.
func detectGenre(name, kind string) string {
	g := genreByKeywords(name)
	if g != "" {
		return g
	}
	if kind == "talk" || kind == "podcast" {
		return genreTalk
	}
	return genrePop
}

func genreByKeywords(name string) string {
	lower := strings.ToLower(name)
	for _, grp := range genreGroups {
		for _, kw := range grp.kws {
			if strings.Contains(lower, kw) {
				return grp.name
			}
		}
	}
	return ""
}

var logoMap map[string]string

func init() {
	logoMap = make(map[string]string)
	logoDir := "web/logos"
	filepath.Walk(logoDir, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		name := info.Name()
		low := strings.ToLower(name)
		if !strings.HasSuffix(low, ".svg") && !strings.HasSuffix(low, ".png") && !strings.HasSuffix(low, ".webp") {
			return nil
		}
		key := normalizeLogoKey(name)
		if key != "" {
			rel, _ := filepath.Rel(logoDir, path)
			rel = filepath.ToSlash(rel)
			logoMap[key] = "/logos/" + rel
		}
		return nil
	})
}

func normalizeLogoKey(name string) string {
	s := strings.ToLower(name)
	s = strings.TrimSuffix(s, ".svg")
	s = strings.TrimSuffix(s, ".png")
	s = strings.TrimSuffix(s, ".webp")
	for _, kw := range []string{"logo", "gtaiv", "gtav", "gtavc", "gtasa", "gtavcs", "gtalcs",
		"gtaiii", "gta3", "gta2", "gta1", "gtao", "building", "logotexture",
		"official", "coloured", "radio", "fm"} {
		s = strings.ReplaceAll(s, kw, " ")
	}
	s = strings.Map(func(r rune) rune {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			return r
		}
		return -1
	}, s)
	return s
}

func findLogoForStation(stName string) string {
	key := normalizeLogoKey(stName)
	if key == "" {
		return ""
	}
	if p, ok := logoMap[key]; ok {
		return p
	}
	// try substring match: logo key contains station key or vice versa
	for lk, lp := range logoMap {
		if lk != "" && key != "" && (strings.Contains(lk, key) || strings.Contains(key, lk)) {
			return lp
		}
	}
	return ""
}

type Channel struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Logo  string `json:"logo"`
	Type  string `json:"type"`
	Pack  string `json:"pack"`
	Game  string `json:"game"`
	Genre string `json:"genre"`
}

type SearchSong struct {
	Key     string  `json:"key"`
	Title   string  `json:"title"`
	Artist  string  `json:"artist"`
	Dur     float64 `json:"dur"`
	Pack    string  `json:"pack"`
	Station string  `json:"station"`
	Game    string  `json:"game"`
	Logo    string  `json:"logo"`
	URL     string  `json:"url"`
}

func (r *Radio) SearchSongs(query string) []SearchSong {
	q := strings.ToLower(strings.TrimSpace(query))
	var results []SearchSong
	for _, p := range r.lib.Packs {
		pn := filepath.Base(p.Path)
		game := p.Game
		if game == "" {
			game = "GTA VI"
		}
		// Skip advert pools and news blocks
		for _, st := range p.Stations {
			if st.Kind == "adverts" || st.Kind == "news" {
				continue
			}
			// Songs
			for _, s := range st.Songs {
				if q == "" || strings.Contains(strings.ToLower(s.Title), q) || strings.Contains(strings.ToLower(s.Artist), q) || strings.Contains(strings.ToLower(st.Name), q) || strings.Contains(strings.ToLower(game), q) || strings.Contains(strings.ToLower(pn), q) {
					results = append(results, SearchSong{
						Key: s.Key, Title: s.Title, Artist: s.Artist, Dur: s.Dur,
						Pack: pn, Station: st.Name, Game: game, Logo: st.Logo,
						URL: "/stream/" + pn + "/" + s.Key,
					})
				}
			}
			// Podcasts
			for _, pod := range p.Podcasts {
				for _, ep := range pod.Episodes {
					if q == "" || strings.Contains(strings.ToLower(ep.Title), q) || strings.Contains(strings.ToLower(pod.Name), q) || strings.Contains(strings.ToLower(game), q) || strings.Contains(strings.ToLower(pn), q) {
						results = append(results, SearchSong{
							Key: ep.Key, Title: ep.Title, Artist: pod.Name, Dur: ep.Dur,
							Pack: pn, Station: pod.Name, Game: game, Logo: pod.Logo,
							URL: "/stream/" + pn + "/" + ep.Key,
						})
					}
				}
			}
			// Playlists
			for _, pl := range p.Playlists {
				for _, tr := range pl.Tracks {
					if q == "" || strings.Contains(strings.ToLower(tr.Title), q) || strings.Contains(strings.ToLower(pl.Name), q) || strings.Contains(strings.ToLower(game), q) || strings.Contains(strings.ToLower(pn), q) {
						results = append(results, SearchSong{
							Key: tr.Key, Title: tr.Title, Artist: pl.Name, Dur: tr.Dur,
							Pack: pn, Station: pl.Name, Game: game, Logo: pl.Logo,
							URL: "/stream/" + pn + "/" + tr.Key,
						})
					}
				}
			}
		}
	}
	return results
}

type channelState struct {
	State            string
	History          []string
	LastNews         float64
	PodIdx           int
	PlayIdx          int
	TransitionDone   bool
	PendingState     string
	SongsSinceAd     int
	SongsSinceNews   int
	RemainingAds     int
	RemainingNews    int
	CurrentSeg       *Segment
	StartedAt        time.Time
	Duration         float64
	IndepGenre       string
	IndepRemSec      float64
	LastGame         string
	Upcoming         []Segment
}

type Radio struct {
	lib         *Library
	mu          sync.Mutex
	states      map[string]*channelState
	Ads         bool
	News        bool
	DJ          bool
	Talk        bool
	Jingles     bool
	LegacyDir   string
	LegacyFiles []LegacyFile
}

func NewRadio(lib *Library, ads, news, dj, talk, jingles bool, legacyDir string) *Radio {
	r := &Radio{lib: lib, states: make(map[string]*channelState), Ads: ads, News: news, DJ: dj, Talk: talk, Jingles: jingles, LegacyDir: legacyDir}
	if legacyDir != "" {
		r.LegacyFiles = ScanLegacyDirectory(legacyDir)
	}
	return r
}

func (r *Radio) channelKey(pack, name string) string { return pack + "#" + name }

func (r *Radio) getState(key string) *channelState {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.states[key]; ok {
		return s
	}
	s := &channelState{State: ""}
	r.states[key] = s
	return s
}

// resolve pack by filename
func (r *Radio) packByName(name string) *Pack {
	return r.lib.PackByName(name)
}

func (r *Radio) findStation(packName, stationName string) (Station, *Pack, bool) {
	p := r.lib.PackByName(packName)
	if p == nil {
		return Station{}, nil, false
	}
	for i := range p.Stations {
		if p.Stations[i].Name == stationName {
			return p.Stations[i], p, true
		}
	}
	return Station{}, nil, false
}

func (r *Radio) findPodcast(packName, name string) (Podcast, *Pack, bool) {
	p := r.lib.PackByName(packName)
	if p == nil {
		return Podcast{}, nil, false
	}
	for i := range p.Podcasts {
		if p.Podcasts[i].Name == name {
			return p.Podcasts[i], p, true
		}
	}
	return Podcast{}, nil, false
}

func (r *Radio) findPlaylist(packName, name string) (Playlist, *Pack, bool) {
	p := r.lib.PackByName(packName)
	if p == nil {
		return Playlist{}, nil, false
	}
	for i := range p.Playlists {
		if p.Playlists[i].Name == name {
			return p.Playlists[i], p, true
		}
	}
	return Playlist{}, nil, false
}

func (r *Radio) findNewsBlock(packName, name string) (NewsBlock, *Pack, bool) {
	p := r.lib.PackByName(packName)
	if p == nil {
		return NewsBlock{}, nil, false
	}
	for i := range p.News {
		if p.News[i].Name == name {
			return p.News[i], p, true
		}
	}
	return NewsBlock{}, nil, false
}

func (r *Radio) trackInfo(packName string, it Item) TrackInfo {
	return TrackInfo{
		Key:     it.Key,
		Title:   it.Title,
		Artist:  "",
		Dur:     it.Dur,
		Pack:    packName,
		URL:     "/stream/" + packName + "/" + it.Key,
	}
}

func (r *Radio) songInfo(packName, game string, st Station, s Song) TrackInfo {
	artist := s.Artist
	if artist == "" || strings.EqualFold(artist, "Unknown") {
		artist = st.Name
	}
	return TrackInfo{
		Key:     s.Key,
		Title:   s.Title,
		Artist:  artist,
		Dur:     s.Dur,
		Pack:    packName,
		URL:     "/stream/" + packName + "/" + s.Key,
		Game:    game,
		Genre:   detectGenre(st.Name, st.Kind),
		Station: st.Name,
	}
}

func (r *Radio) pickWeighted(transitions []interface{}) (string, []interface{}) {
	if len(transitions) == 0 {
		return "", nil
	}
	// each entry: [nextState, weightOrCue, ...]
	type cand struct {
		next  string
		w     float64
		extra []interface{}
	}
	var cands []cand
	for _, t := range transitions {
		arr, ok := t.([]interface{})
		if !ok || len(arr) == 0 {
			continue
		}
		next, _ := arr[0].(string)
		w := 1.0
		var extra []interface{}
		if len(arr) > 1 {
			if n, ok := arr[1].(float64); ok {
				w = n
				extra = arr[2:]
			} else if _, ok := arr[1].([]interface{}); ok {
				// cue only, weight implicit 1
				extra = arr[1:]
			}
		}
		cands = append(cands, cand{next: next, w: w, extra: extra})
	}
	if len(cands) == 0 {
		return "", nil
	}
	total := 0.0
	for _, c := range cands {
		total += c.w
	}
	if total <= 0 {
		total = float64(len(cands))
	}
	rnd := rand.Float64() * total
	acc := 0.0
	for _, c := range cands {
		acc += c.w
		if rnd < acc {
			return c.next, c.extra
		}
	}
	last := cands[len(cands)-1]
	return last.next, last.extra
}

func (r *Radio) NextSegment(packName, stationName string, forceAdvance bool) Segment {
	// Handle legacy channels
	if packName == "legacy" {
		for _, lf := range r.LegacyFiles {
			if lf.RelPath == stationName {
				return Segment{Type: "legacy", State: lf.Game, Track: &TrackInfo{Title: lf.Title, Artist: lf.Game, 		URL: "/legacy-stream/" + url.PathEscape(stationName)}}
			}
		}
		return Segment{Type: "error", State: "error"}
	}
	st, p, ok := r.findStation(packName, stationName)
	if !ok {
		// try podcast
		pod, pp, ok2 := r.findPodcast(packName, stationName)
		if ok2 {
			return r.nextPodcast(packName, pod, pp)
		}
		// try playlist
		pl, pp2, ok3 := r.findPlaylist(packName, stationName)
		if ok3 {
			return r.nextPlaylist(packName, pl, pp2)
		}
		// news block
		nb, pp3, ok4 := r.findNewsBlock(packName, stationName)
		if ok4 {
			return r.nextNewsBlock(packName, nb, pp3)
		}
		return Segment{Type: "error", State: "error"}
	}
	_ = p
	key := r.channelKey(packName, stationName)
	cs := r.getState(key)

	if forceAdvance || cs.CurrentSeg == nil || cs.Duration <= 0 {
		r.fillUpcoming(packName, st, cs, 2)
		if len(cs.Upcoming) == 0 {
			r.fillUpcoming(packName, st, cs, 2)
		}
		seg := cs.Upcoming[0]
		cs.Upcoming = cs.Upcoming[1:]
		r.fillUpcoming(packName, st, cs, 2)
		cs.CurrentSeg = &seg
		cs.StartedAt = time.Now()
		cs.Duration = segDuration(&seg)
		seg.Offset = 0
		seg.Upcoming = tracksToUpcoming(cs.Upcoming)
		return r.ensureValidSegment(packName, st, cs, seg)
	}

	elapsed := time.Since(cs.StartedAt).Seconds()
	steps := 0
	for elapsed >= cs.Duration && steps < 20 {
		elapsed -= cs.Duration
		r.fillUpcoming(packName, st, cs, 2)
		if len(cs.Upcoming) == 0 {
			r.fillUpcoming(packName, st, cs, 2)
		}
		next := cs.Upcoming[0]
		cs.Upcoming = cs.Upcoming[1:]
		r.fillUpcoming(packName, st, cs, 2)
		cs.CurrentSeg = &next
		cs.StartedAt = time.Now()
		cs.Duration = segDuration(&next)
		steps++
	}
	if elapsed >= cs.Duration {
		seg := *cs.CurrentSeg
		seg.Offset = 0
		cs.StartedAt = time.Now()
		cs.Duration = segDuration(&seg)
		r.fillUpcoming(packName, st, cs, 2)
		seg.Upcoming = tracksToUpcoming(cs.Upcoming)
		return r.ensureValidSegment(packName, st, cs, seg)
	}
	out := *cs.CurrentSeg
	out.Offset = elapsed
	r.fillUpcoming(packName, st, cs, 2)
	out.Upcoming = tracksToUpcoming(cs.Upcoming)
	return r.ensureValidSegment(packName, st, cs, out)
}

func (r *Radio) ensureValidSegment(packName string, st Station, cs *channelState, seg Segment) Segment {
	if seg.Track != nil && seg.Track.URL != "" {
		return seg
	}
	// Fall back to music if the chosen segment has no valid track
	return r.nextMusic(packName, st, cs)
}

func (r *Radio) fillUpcoming(packName string, st Station, cs *channelState, target int) {
	for len(cs.Upcoming) < target {
		seg := r.advanceSegment(packName, st, cs)
		cs.Upcoming = append(cs.Upcoming, seg)
	}
}

func tracksToUpcoming(upcoming []Segment) []TrackInfo {
	var result []TrackInfo
	for _, s := range upcoming {
		if s.Track != nil {
			result = append(result, *s.Track)
		}
	}
	return result
}

func (r *Radio) advanceSegment(packName string, st Station, cs *channelState) Segment {
	// Handle remaining ads in a multi-part ad block
	if cs.RemainingAds > 0 {
		cs.RemainingAds--
		if cs.RemainingAds == 0 {
			// After last ad, play a jingle if available
			if len(st.Jingles) > 0 {
				cs.State = "ident"
				return r.nextIdent(packName, st, cs)
			}
		}
		cs.State = "advert"
		return r.nextAd(packName, st, cs)
	}
	// Handle remaining news in a multi-part news block
	if cs.RemainingNews > 0 {
		cs.RemainingNews--
		if cs.RemainingNews == 0 {
			// After last news, play a jingle if available
			if len(st.Jingles) > 0 {
				cs.State = "ident"
				return r.nextIdent(packName, st, cs)
			}
		}
		cs.State = "news"
		return r.nextNews(packName, st, cs)
	}

	var nextState string
	// Respect pending state (for transition clips)
	if cs.PendingState != "" {
		nextState = cs.PendingState
		cs.PendingState = ""
	} else {
		transitions := []interface{}{}
		if st.Rules.Table != nil {
			if t, ok := st.Rules.Table[cs.State]; ok {
				transitions = t
			} else if t, ok := st.Rules.Table[""]; ok {
				transitions = t
			}
		}
		// First play: always start with music, unless talk station or no songs
		if cs.State == "" {
			if st.Kind == "talk" || len(st.Songs) == 0 {
				cs.State = "talk"
				return r.nextTalk(packName, st, cs)
			}
			cs.State = "music"
			return r.nextMusic(packName, st, cs)
		}
		nextState, _ = r.pickWeighted(transitions)
		if nextState == "" {
			nextState = "music"
		}
	// Respect content toggles
	switch nextState {
	case "advert":
		if !r.Ads {
			nextState = "music"
		} else if cs.SongsSinceAd < 4 {
			nextState = "music"
		}
	case "news":
		if !r.News {
			nextState = "music"
		} else if cs.SongsSinceNews < 5 {
			nextState = "music"
		}
	case "dj_banter", "dj_banter_story":
			if !r.DJ {
				nextState = "music"
			}
		case "talk":
			if !r.Talk {
				nextState = "music"
			}
		case "ident":
			if !r.Jingles {
				nextState = "music"
			}
		}
	}
	cs.State = nextState

	switch nextState {
	case "music":
		cs.SongsSinceAd++
		cs.SongsSinceNews++
		return r.nextMusic(packName, st, cs)
	case "advert":
		// Set up multi-part ad block: 2-3 ads
		cs.RemainingAds = 2 + rand.Intn(2) // 2 or 3
		cs.SongsSinceAd = 0
		cs.RemainingAds-- // first ad now
		return r.nextAd(packName, st, cs)
	case "news":
		// Set up multi-part news block: 1-2 news
		cs.RemainingNews = 1 + rand.Intn(2) // 1 or 2
		cs.SongsSinceNews = 0
		cs.RemainingNews-- // first news now
		return r.nextNews(packName, st, cs)
	case "dj_banter":
		return r.nextDJBanter(packName, st, cs, false)
	case "dj_banter_story":
		return r.nextDJBanter(packName, st, cs, true)
	case "ident":
		return r.nextIdent(packName, st, cs)
	case "talk":
		return r.nextTalk(packName, st, cs)
	default:
		return r.nextMusic(packName, st, cs)
	}
}

func segDuration(seg *Segment) float64 {
	if seg != nil && seg.Track != nil && seg.Track.Dur > 0 {
		return seg.Track.Dur
	}
	return 5.0
}

func (seg *Segment) Clone() *Segment {
	if seg == nil {
		return nil
	}
	c := *seg
	if seg.Track != nil {
		t := *seg.Track
		c.Track = &t
	}
	if seg.Jingles != nil {
		c.Jingles = append([]TrackInfo{}, seg.Jingles...)
	}
	if seg.DJIntro != nil {
		c.DJIntro = append([]DJPoint{}, seg.DJIntro...)
	}
	if seg.DJOutro != nil {
		c.DJOutro = append([]DJPoint{}, seg.DJOutro...)
	}
	return &c
}

func (cs *channelState) Clone() *channelState {
	clone := &channelState{
		State:            cs.State,
		LastNews:         cs.LastNews,
		PodIdx:           cs.PodIdx,
		PlayIdx:          cs.PlayIdx,
		TransitionDone:   cs.TransitionDone,
		PendingState:     cs.PendingState,
		SongsSinceAd:     cs.SongsSinceAd,
		SongsSinceNews:   cs.SongsSinceNews,
		RemainingAds:     cs.RemainingAds,
		RemainingNews:    cs.RemainingNews,
		Duration:         cs.Duration,
		IndepGenre:       cs.IndepGenre,
		IndepRemSec:      cs.IndepRemSec,
		LastGame:         cs.LastGame,
		History:          append([]string{}, cs.History...),
		Upcoming:         append([]Segment{}, cs.Upcoming...),
	}
	if cs.CurrentSeg != nil {
		clone.CurrentSeg = cs.CurrentSeg.Clone()
	}
	if !cs.StartedAt.IsZero() {
		clone.StartedAt = cs.StartedAt
	}
	return clone
}

// PreviewUpcoming returns the already-planned upcoming segments for a channel
// (filled up to n), without advancing the real playback state. It mirrors the
// queue that NextSegment() will consume, so prewarm and the real next song stay
// identical.
func (r *Radio) PreviewUpcoming(packName, stationName string, n int) []Segment {
	if packName == "legacy" {
		return nil
	}
	st, _, ok := r.findStation(packName, stationName)
	if !ok {
		return nil
	}
	key := r.channelKey(packName, stationName)
	cs := r.getState(key)
	r.fillUpcoming(packName, st, cs, n)
	if len(cs.Upcoming) > n {
		return cs.Upcoming[:n]
	}
	return cs.Upcoming
}

func (r *Radio) nextMusic(packName string, st Station, cs *channelState) Segment {
	if st.Name == "Independence FM" || len(st.Songs) == 0 {
		// try independence pool
		pool := independencePool
		if len(pool) > 0 {
			// avoid immediate repeat
			var cands []TrackInfo
			for _, t := range pool {
				repeat := false
				for _, h := range cs.History {
					if h == t.Key {
						repeat = true
						break
					}
				}
				if !repeat {
					cands = append(cands, t)
				}
			}
			if len(cands) == 0 {
				cands = pool
				cs.History = nil
			}
			chosen := cands[rand.Intn(len(cands))]
			cs.History = append(cs.History, chosen.Key)
			if len(cs.History) > 5 {
				cs.History = cs.History[len(cs.History)-5:]
			}
			seg := Segment{State: "music", Type: "song", Track: &TrackInfo{}}
			*seg.Track = chosen
			return seg
		}
		// fallback: 10-15 min genre blocks across all GTA games
		type indepCand struct {
			info  TrackInfo
			genre string
			game  string
		}
		var all []indepCand
		genreSet := map[string]bool{}
		for _, p := range r.lib.Packs {
			pn := filepath.Base(p.Path)
			gm := p.Game
			if gm == "" {
				gm = "GTA VI"
			}
			for _, s := range p.Stations {
				if s.Kind == "adverts" || s.Kind == "news" || s.Kind == "talk" || s.Kind == "podcast" || strings.Contains(strings.ToLower(s.Name), "commercial") {
					continue
				}
				g := detectGenre(s.Name, s.Kind)
				for _, song := range s.Songs {
					if song.Key == "" || song.Dur <= 0 {
						continue
					}
					all = append(all, indepCand{info: r.songInfo(pn, gm, s, song), genre: g, game: gm})
					genreSet[g] = true
				}
			}
		}
		if len(all) == 0 {
			return Segment{Type: "jingle", State: "music"}
		}
		if cs.IndepGenre == "" || !genreSet[cs.IndepGenre] || cs.IndepRemSec <= 0 {
			var genres []string
			for g := range genreSet {
				genres = append(genres, g)
			}
			cs.IndepGenre = genres[rand.Intn(len(genres))]
			cs.IndepRemSec = float64(600 + rand.Intn(301)) // 10 bis 15 Minuten (600–900 Sek.)
		}
		var cands []indepCand
		for _, c := range all {
			if c.genre != cs.IndepGenre {
				continue
			}
			repeat := false
			for _, h := range cs.History {
				if h == c.info.Key {
					repeat = true
					break
				}
			}
			if !repeat {
				cands = append(cands, c)
			}
		}
		if len(cands) == 0 {
			cs.History = nil
			for _, c := range all {
				if c.genre == cs.IndepGenre {
					cands = append(cands, c)
				}
			}
		}
		var diffGame []indepCand
		for _, c := range cands {
			if c.game != cs.LastGame {
				diffGame = append(diffGame, c)
			}
		}
		if len(diffGame) > 0 {
			cands = diffGame
		}
		chosen := cands[rand.Intn(len(cands))]
		cs.LastGame = chosen.game
		cs.IndepRemSec -= chosen.info.Dur
		cs.History = append(cs.History, chosen.info.Key)
		if len(cs.History) > 8 {
			cs.History = cs.History[len(cs.History)-8:]
		}
		seg := Segment{State: "music", Type: "song", Track: &TrackInfo{}}
		*seg.Track = chosen.info
		if r.DJ && len(st.Voices) > 0 && rand.Float64() < 0.4 {
			v := st.Voices[rand.Intn(len(st.Voices))]
			seg.DJIntro = append(seg.DJIntro, DJPoint{Start: 0.5, End: 0.5 + v.Dur, Keys: []string{v.Key}})
		}
		return seg
	}
	if len(st.Songs) == 0 {
		return Segment{Type: "jingle", State: "music"}
	}
	// weighted pick by Cue (default 1)
	type cand struct {
		song Song
		w    float64
	}
	var cands []cand
	for _, s := range st.Songs {
		w := s.Cue
		if w <= 0 {
			w = 1
		}
		// avoid immediate repeat
		repeat := false
		for _, h := range cs.History {
			if h == s.Key {
				repeat = true
				break
			}
		}
		if repeat {
			continue
		}
		cands = append(cands, cand{s, w})
	}
	if len(cands) == 0 {
		// reset history
		cs.History = nil
		for _, s := range st.Songs {
			w := s.Cue
			if w <= 0 {
				w = 1
			}
			cands = append(cands, cand{s, w})
		}
	}
	total := 0.0
	for _, c := range cands {
		total += c.w
	}
	rnd := rand.Float64() * total
	acc := 0.0
	var chosen Song
	for _, c := range cands {
		acc += c.w
		if rnd < acc {
			chosen = c.song
			break
		}
	}
	if chosen.Key == "" && len(cands) > 0 {
		chosen = cands[len(cands)-1].song
	}
	// update history (keep last 5)
	cs.History = append(cs.History, chosen.Key)
	if len(cs.History) > 5 {
		cs.History = cs.History[len(cs.History)-5:]
	}

	game := "GTA VI"
	if p2 := r.lib.PackByName(packName); p2 != nil && p2.Game != "" {
		game = p2.Game
	}
	seg := Segment{State: "music", Type: "song", Track: &TrackInfo{}}
	*seg.Track = r.songInfo(packName, game, st, chosen)
	// DJ intro/outro
	if r.DJ && chosen.DJ != nil {
		// Intro: [start, end, [keys]]
		if len(chosen.DJ.Intro) >= 3 {
			if s, ok := chosen.DJ.Intro[0].(float64); ok {
				e, _ := chosen.DJ.Intro[1].(float64)
				keys := []string{}
				if arr, ok := chosen.DJ.Intro[2].([]interface{}); ok {
					for _, k := range arr {
						if ks, ok := k.(string); ok {
							keys = append(keys, ks)
						}
					}
				}
				seg.DJIntro = append(seg.DJIntro, DJPoint{Start: s, End: e, Keys: keys})
			}
		}
		if len(chosen.DJ.Outro) >= 3 {
			if s, ok := chosen.DJ.Outro[0].(float64); ok {
				e, _ := chosen.DJ.Outro[1].(float64)
				keys := []string{}
				if arr, ok := chosen.DJ.Outro[2].([]interface{}); ok {
					for _, k := range arr {
						if ks, ok := k.(string); ok {
							keys = append(keys, ks)
						}
					}
				}
				seg.DJOutro = append(seg.DJOutro, DJPoint{Start: s, End: e, Keys: keys})
			}
		}
	}
	return seg
}

func (r *Radio) nextAd(packName string, st Station, cs *channelState) Segment {
	if len(st.Toads) > 0 && !cs.TransitionDone {
		cs.TransitionDone = true
		cs.PendingState = "advert"
		k := st.Toads[rand.Intn(len(st.Toads))]
		ti := TrackInfo{Key: k, Title: "transition", Pack: packName, URL: "/stream/" + packName + "/" + k}
		return Segment{State: "transition", Type: "transition", Track: &ti}
	}
	cs.TransitionDone = false
	// Use station ads if available, otherwise fall back to central advert pack
	ads := st.Ads
	adPackName := packName
	if len(ads) == 0 {
		// Find central advert pack with same game
		currentGame := ""
		for _, p := range r.lib.Packs {
			if filepath.Base(p.Path) == packName {
				currentGame = p.Game
				if currentGame == "" {
					currentGame = "GTA VI"
				}
				break
			}
		}
		for _, p := range r.lib.Packs {
			if p.Game != currentGame && currentGame != "" {
				continue
			}
			if len(p.Stations) > 0 && p.Stations[0].Kind == "adverts" {
				ads = p.Stations[0].Ads
			if len(ads) == 0 {
				// Convert songs to items
				for _, s := range p.Stations[0].Songs {
					ads = append(ads, Item{Key: s.Key, Title: s.Title, Dur: s.Dur})
				}
			}
				adPackName = filepath.Base(p.Path)
				break
			}
		}
	}
	if len(ads) == 0 {
		return r.nextMusic(packName, st, cs)
	}
	ad := ads[rand.Intn(len(ads))]
	ti := r.trackInfo(adPackName, ad)
	return Segment{State: "advert", Type: "ad", Track: &ti}
}

func (r *Radio) nextNews(packName string, st Station, cs *channelState) Segment {
	if len(st.Tonews) > 0 && !cs.TransitionDone {
		cs.TransitionDone = true
		cs.PendingState = "news"
		k := st.Tonews[rand.Intn(len(st.Tonews))]
		ti := TrackInfo{Key: k, Title: "transition", Pack: packName, URL: "/stream/" + packName + "/" + k}
		return Segment{State: "transition", Type: "transition", Track: &ti}
	}
	cs.TransitionDone = false
	// determine current pack's game
	currentGame := ""
	for _, p := range r.lib.Packs {
		if filepath.Base(p.Path) == packName {
			currentGame = p.Game
			if currentGame == "" {
				currentGame = "GTA VI"
			}
			break
		}
	}
	// try to find a news pack matching the current game
	for _, p := range r.lib.Packs {
		if currentGame != "" && p.Game != "" && p.Game != currentGame {
			continue
		}
		if len(p.News) > 0 {
			nb := p.News[0]
			if len(nb.Items) > 0 {
				it := nb.Items[rand.Intn(len(nb.Items))]
				ti := r.trackInfo(filepath.Base(p.Path), it)
				return Segment{State: "news", Type: "news", Track: &ti}
			}
		}
	}
	// fallback: try ANY loaded newspak
	for _, p := range r.lib.Packs {
		if len(p.News) > 0 {
			nb := p.News[0]
			if len(nb.Items) > 0 {
				it := nb.Items[rand.Intn(len(nb.Items))]
				ti := r.trackInfo(filepath.Base(p.Path), it)
				return Segment{State: "news", Type: "news", Track: &ti}
			}
		}
	}
	// prevent double jingle: if last state was jingle, go to music
	if cs.State == "news" && len(st.Jingles) > 0 {
		// don't play another jingle immediately
		return r.nextMusic(packName, st, cs)
	}
	if len(st.Jingles) > 0 {
		j := st.Jingles[rand.Intn(len(st.Jingles))]
		ti := r.trackInfo(packName, j)
		return Segment{State: "news", Type: "jingle", Track: &ti}
	}
	return r.nextMusic(packName, st, cs)
}

func (r *Radio) nextDJBanter(packName string, st Station, cs *channelState, story bool) Segment {
	hour := time.Now().Hour()
	var voices []Item
	for _, v := range st.Voices {
		keyLower := strings.ToLower(v.Key)
		isMorning := strings.Contains(keyLower, "morning")
		isEvening := strings.Contains(keyLower, "evening") || strings.Contains(keyLower, "night")
		if isMorning {
			if hour >= 5 && hour <= 11 {
				voices = append(voices, v)
			}
		} else if isEvening {
			if hour >= 18 || hour <= 4 {
				voices = append(voices, v)
			}
		} else {
			voices = append(voices, v)
		}
	}
	if len(voices) == 0 {
		voices = st.Voices
	}
	if len(voices) == 0 {
		return r.nextMusic(packName, st, cs)
	}
	v := voices[rand.Intn(len(voices))]
	vi := r.trackInfo(packName, v)
	seg := Segment{State: "dj_banter", Type: "voice", Track: &vi}
	// deterministic bed selection via fnv hash
	if len(st.Beds) > 0 {
		h := fnv.New32a()
		h.Write([]byte(st.Name + ":" + timeNowMinute()))
		idx := int(h.Sum32()) % len(st.Beds)
		if idx < 0 {
			idx = -idx
		}
		b := st.Beds[idx]
		bi := r.trackInfo(packName, b)
		seg.Jingles = append(seg.Jingles, bi)
	}
	if story {
		seg.State = "dj_banter_story"
	}
	return seg
}

func (r *Radio) nextIdent(packName string, st Station, cs *channelState) Segment {
	if len(st.Jingles) == 0 {
		return r.nextMusic(packName, st, cs)
	}
	j := st.Jingles[rand.Intn(len(st.Jingles))]
	ti := r.trackInfo(packName, j)
	return Segment{State: "ident", Type: "jingle", Track: &ti}
}

func (r *Radio) nextTalk(packName string, st Station, cs *channelState) Segment {
	if len(st.Talk) > 0 {
		t := st.Talk[rand.Intn(len(st.Talk))]
		ti := r.trackInfo(packName, t)
		return Segment{State: "talk", Type: "talk", Track: &ti}
	}
	return r.nextMusic(packName, st, cs)
}

func (r *Radio) nextPodcast(packName string, pod Podcast, p *Pack) Segment {
	_ = p
	if len(pod.Episodes) == 0 {
		// fall back to music if no episodes
		cs := r.getState(r.channelKey(packName, pod.Name))
		st := Station{Name: pod.Name, Songs: nil, Jingles: nil, Voices: nil, Beds: nil, Talk: nil, Ads: nil, Kind: "music"}
		return r.nextMusic(packName, st, cs)
	}
	ep := pod.Episodes[0]
	cs := r.getState(r.channelKey(packName, pod.Name))
	idx := cs.PodIdx % len(pod.Episodes)
	ep = pod.Episodes[idx]
	cs.PodIdx++
	ti := TrackInfo{
		Key:     ep.Key,
		Title:   ep.Title,
		Artist:  pod.Name,
		Dur:     ep.Dur,
		Pack:    packName,
		URL:     "/stream/" + packName + "/" + ep.Key,
	}
	return Segment{State: "podcast", Type: "podcast", Track: &ti}
}

func (r *Radio) nextPlaylist(packName string, pl Playlist, p *Pack) Segment {
	if len(pl.Tracks) == 0 {
		// fall back to music if playlist has no tracks
		cs := r.getState(r.channelKey(packName, pl.Name))
		st := Station{Name: pl.Name, Songs: nil, Jingles: nil, Voices: nil, Beds: nil, Talk: nil, Ads: nil, Kind: "music"}
		return r.nextMusic(packName, st, cs)
	}
	tr := pl.Tracks[0]
	cs := r.getState(r.channelKey(packName, pl.Name))
	idx := cs.PlayIdx % len(pl.Tracks)
	tr = pl.Tracks[idx]
	cs.PlayIdx++
	ti := TrackInfo{
		Key:     tr.Key,
		Title:   tr.Title,
		Artist:  pl.Name,
		Dur:     tr.Dur,
		Pack:    packName,
		URL:     "/stream/" + packName + "/" + tr.Key,
	}
	return Segment{State: "playlist", Type: "playlist", Track: &ti}
}

func (r *Radio) nextNewsBlock(packName string, nb NewsBlock, p *Pack) Segment {
	if len(nb.Items) == 0 {
		return Segment{Type: "error", State: "error"}
	}
	it := nb.Items[rand.Intn(len(nb.Items))]
	ti := TrackInfo{
		Key:     it.Key,
		Title:   it.Title,
		Artist:  nb.Name,
		Dur:     it.Dur,
		Pack:    packName,
		URL:     "/stream/" + packName + "/" + it.Key,
	}
	return Segment{State: "news", Type: "news", Track: &ti}
}

var gta4LogoAliases = map[string]string{
	"electro-choc": "/logos/Electrochock.webp",
	"electro choc": "/logos/Electrochock.webp",
	"the beat 102.7": "/logos/The_Beat-GTAIV.webp",
	"the classics 104.1": "/logos/The_Classics-GTAIV.webp",
	"fusion fm": "/logos/Fusion-FM-Logo,_IV.webp",
	"if99": "/logos/IF99.webp",
	"international funk 99": "/logos/IF99.webp",
	"independence fm": "/logos/IndependenceFM.svg",
	"jazz nation radio 108.5": "/logos/JazzNationRadio-GTAIV-Logo.webp",
	"jnr": "/logos/JazzNationRadio-GTAIV-Logo.webp",
	"the journey": "/logos/TheJourney.webp",
	"k109 the studio": "/logos/K109.webp",
	"l.c.h.c.": "/logos/Lchc.webp",
	"liberty city hardcore": "/logos/Lchc.webp",
	"liberty rock radio": "/logos/Liberty_Rock_Radio.webp",
	"massive b soundsystem": "/logos/MassiveBSoundsystem.webp",
	"public liberty radio": "/logos/Public_Liberty_Radio.webp",
	"plr": "/logos/Public_Liberty_Radio.webp",
	"radio broker": "/logos/Radio_Broker.webp",
	"ramjam fm": "/logos/RamJam_FM.webp",
	"san juan sounds": "/logos/San_Juan_Sounds.webp",
	"self-actualization fm": "/logos/Self-Actualization_FM.webp",
	"tuff gong radio": "/logos/Tuff_Gong.webp",
	"tuff gong": "/logos/Tuff_Gong.webp",
	"the vibe 98.8": "/logos/TheVibe98.8.webp",
	"vice city fm": "/logos/ViceCityFM.webp",
	"vladivostok fm": "/logos/VladivostokFM.webp",
	"wktt talk radio": "/logos/WKTTtalkradio.webp",
	"beat 102.7": "/logos/The_Beat-GTAIV.webp",
	"classics 104.1": "/logos/The_Classics-GTAIV.webp",
	"vibe 98.8": "/logos/TheVibe98.8.webp",
	"jazz nation radio": "/logos/JazzNationRadio-GTAIV-Logo.webp",
	"lchc": "/logos/Lchc.webp",
	"wktt": "/logos/WKTTtalkradio.webp",
	"the beat": "/logos/The_Beat-GTAIV.webp",
	"the classics": "/logos/The_Classics-GTAIV.webp",
	"the vibe": "/logos/TheVibe98.8.webp",
	"integrity 2.0": "/logos/wiki/Integrity-GTAIV-Logo.png",
}

func gta4LogoFor(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	if l, ok := gta4LogoAliases[lower]; ok {
		return l
	}
	// contains fallback: longest keys first
	var keys []string
	for k := range gta4LogoAliases {
		keys = append(keys, k)
	}
	// sort by length desc
	for i := 0; i < len(keys); i++ {
		for j := i + 1; j < len(keys); j++ {
			if len(keys[j]) > len(keys[i]) {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	for _, k := range keys {
		if strings.Contains(lower, k) {
			return gta4LogoAliases[k]
		}
	}
	return ""
}

func (r *Radio) ListChannels() []Channel {
	var out []Channel
	// Collect GTA-IV station names covered by radiopak files
	gta4PakNames := map[string]bool{}
	for _, p := range r.lib.Packs {
		if p.Game != "GTA IV" {
			continue
		}
		for _, st := range p.Stations {
			gta4PakNames[strings.ToLower(st.Name)] = true
		}
	}
	// Legacy files: skip those whose title is already a GTA-IV radiopak station
	for _, lf := range r.LegacyFiles {
		if lf.Kind == "adverts" || strings.Contains(strings.ToLower(lf.Title), "commercial") {
			continue
		}
		if lf.Game == "GTA IV" && gta4PakNames[strings.ToLower(lf.Title)] {
			continue
		}
		out = append(out, Channel{ID: "legacy#" + lf.RelPath, Name: lf.Title, Logo: lf.Logo, Type: lf.Kind, Pack: lf.Game, Game: lf.Game, Genre: lf.Genre})
	}
	for _, p := range r.lib.Packs {
		pn := filepath.Base(p.Path)
		game := p.Game
		if game == "" {
			game = "GTA VI"
		}
		for _, st := range p.Stations {
			kind := st.Kind
			if kind == "" {
				kind = "music"
			}
			if kind == "adverts" || kind == "news" || strings.Contains(strings.ToLower(st.Name), "commercial") {
				continue
			}
			logo := st.Logo
			// Normalize filesystem-style logo paths to URL paths
			if logo != "" && !strings.HasPrefix(logo, "/") && !strings.HasPrefix(logo, "data:") && !strings.HasPrefix(logo, "http") {
				if strings.Contains(logo, "logos") {
					idx := strings.Index(logo, "logos")
					logo = "/" + filepath.ToSlash(logo[idx:])
				}
			}
			// GTA IV: explicit alias takes precedence (pack logos often point to missing files)
			if game == "GTA IV" {
				if l := gta4LogoFor(st.Name); l != "" {
					logo = l
				}
			} else {
				// verify st.Logo exists; otherwise clear so findLogoForStation can resolve
				if logo != "" && strings.HasPrefix(logo, "/logos/") {
					if _, err := os.Stat(filepath.Join("web", filepath.FromSlash(strings.TrimPrefix(logo, "/")))); err != nil {
						logo = ""
					}
				} else if logo != "" && !strings.HasPrefix(logo, "/") && !strings.HasPrefix(logo, "data:") && !strings.HasPrefix(logo, "http") {
					// relative pack key
					if _, ok := p.Files[logo]; !ok {
						logo = ""
					}
				}
			}
			if logo == "" {
				if p := findLogoForStation(st.Name); p != "" {
					logo = p
				} else if game == "GTA IV" {
					// borrow logo from LegacyCatalog
					for _, ls := range LegacyCatalog {
						if ls.Game == "GTA IV" && strings.EqualFold(ls.Title, st.Name) {
							logo = ls.Logo
							break
						}
					}
				}
			}
			if logo == "" {
				// game-logo fallback
				switch game {
				case "GTA 1":
					logo = "/logos/wiki/Logo-GTA.png"
				case "GTA London":
					logo = "/logos/wiki/Logo-GTALondon.png"
				case "GTA VI":
					logo = "/logos/wiki/Logo-GTAVI.png"
				}
			}
			if logo == "" {
				initials := ""
				for _, w := range strings.Fields(st.Name) {
					if len(w) > 0 { initials += strings.ToUpper(w[:1]) }
				}
				if len(initials) > 3 { initials = initials[:3] }
				if initials == "" { initials = "??" }
				svg := "<svg xmlns='http://www.w3.org/2000/svg' width='64' height='64'><rect width='64' height='64' rx='8' fill='%23111'/><circle cx='32' cy='32' r='20' fill='%23333'/><text x='32' y='38' font-size='18' text-anchor='middle' fill='%23fff'>" + initials + "</text></svg>"
				logo = "data:image/svg+xml;utf8," + svg
			}
			out = append(out, Channel{ID: pn + "#" + st.Name, Name: st.Name, Logo: logo, Type: kind, Pack: pn, Game: game, Genre: detectGenre(st.Name, kind)})
		}
		for _, pod := range p.Podcasts {
			out = append(out, Channel{ID: pn + "#" + pod.Name, Name: pod.Name, Logo: pod.Logo, Type: "podcast", Pack: pn, Game: game, Genre: genreTalk})
		}
		for _, pl := range p.Playlists {
			out = append(out, Channel{ID: pn + "#" + pl.Name, Name: pl.Name, Logo: pl.Logo, Type: "playlist", Pack: pn, Game: game, Genre: detectGenre(pl.Name, "music")})
		}
	}
	return out
}



var independencePool []TrackInfo

func SetIndependencePool(tracks []TrackInfo) {
	independencePool = tracks
}
