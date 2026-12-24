package main

import (
	"hash/fnv"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// normalizeKey removes extension, leading track numbers, lowercases, and strips
// spaces and common separators/punctuation.
func normalizeKey(s string) string {
	s = strings.ToLower(s)
	// remove extension
	if i := strings.LastIndex(s, "."); i >= 0 {
		s = s[:i]
	}
	// remove leading track numbers like "01 - " or "01. "
	s = strings.TrimSpace(s)
	for len(s) > 0 && (s[0] >= '0' && s[0] <= '9') {
		// skip digits
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		s = s[i:]
		s = strings.TrimLeft(s, " -._")
		if len(s) == 0 {
			break
		}
		// only strip once
		break
	}
	// remove separators and punctuation
	repl := strings.NewReplacer(" ", "", "-", "", "_", "", ".", "", "'", "", "&", "")
	s = repl.Replace(s)
	return s
}

// detectGame detects the GTA game from a relative path.
func detectGame(relPath string) string {
	lower := strings.ToLower(relPath)
	switch {
	case strings.Contains(lower, "gta1") || strings.Contains(lower, "gta 1") || strings.Contains(lower, "grand theft auto 1"):
		return "GTA 1"
	case strings.Contains(lower, "gta2") || strings.Contains(lower, "gta 2") || strings.Contains(lower, "grand theft auto 2"):
		return "GTA 2"
	case strings.Contains(lower, "gta3") || strings.Contains(lower, "gta 3") || strings.Contains(lower, "gta iii") || strings.Contains(lower, "grand theft auto 3") || strings.Contains(lower, "grand theft auto iii"):
		return "GTA III"
	case strings.Contains(lower, "vice city stories") || strings.Contains(lower, "vcs"):
		return "GTA Vice City Stories"
	case strings.Contains(lower, "vice city") || strings.Contains(lower, "vc"):
		return "GTA Vice City"
	case strings.Contains(lower, "san andreas") || strings.Contains(lower, "/sa/") || strings.Contains(lower, "_sa_") || strings.Contains(lower, " sa "):
		return "GTA San Andreas"
		return "GTA San Andreas"
	case strings.Contains(lower, "liberty city stories") || strings.Contains(lower, "lcs"):
		return "GTA Liberty City Stories"
	case strings.Contains(lower, "gta4") || strings.Contains(lower, "gta 4") || strings.Contains(lower, "gta iv") || strings.Contains(lower, "grand theft auto 4") || strings.Contains(lower, "grand theft auto iv"):
		return "GTA IV"
	case strings.Contains(lower, "grand theft auto") || strings.Contains(lower, "gta1") || strings.Contains(lower, "gta 1") || strings.Contains(lower, "1997"):
		return "GTA 1"
	default:
		return "GTA Classics"
	}
}

// LegacyStation describes a known GTA radio station.
type LegacyStation struct {
	Game    string
	Title   string
	Logo    string
	Kind    string
	Genre   string
	Aliases []string
}

// LegacyFile describes a scanned legacy audio file.
type LegacyFile struct {
	RelPath string
	Key     string
	Game    string
	Title   string
	Logo    string
	Kind    string
	Genre   string
}

// LegacyCatalog is the full catalog of GTA 1-IV radio stations.
var LegacyCatalog = []LegacyStation{
	// GTA 1
	{Game: "GTA 1", Title: "Head Radio", Logo: "HeadRadio-GTA2-BuildingLogoTexture.webp", Kind: "music", Aliases: []string{"headradio", "head"}},
	{Game: "GTA 1", Title: "Liberty Soul FM", Logo: "Libertysoulfm.webp", Kind: "music", Aliases: []string{"libertysoulfm", "libertysoul"}},
	{Game: "GTA 1", Title: "Funami FM", Logo: "FunamiFM-GTA2-LogoTexture.webp", Kind: "music", Aliases: []string{"funami", "funamifm"}},
	{Game: "GTA 1", Title: "KING", Logo: "KING-GTA2-BuildingLogoTexture.webp", Kind: "music", Aliases: []string{"king", "kingfm"}},
	{Game: "GTA 1", Title: "Osmosis FM", Logo: "OsmosisFM-GTA2-Logo.webp", Kind: "music", Aliases: []string{"osmosis", "osmosisfm"}},
	{Game: "GTA 1", Title: "Rockstar Radio", Logo: "RockstarRadio-GTA2-Logo.webp", Kind: "music", Aliases: []string{"rockstarradio", "rockstar"}},
	{Game: "GTA 1", Title: "Liberty FM", Logo: "Libertyfm.webp", Kind: "music", Aliases: []string{"libertyfm", "liberty"}},
	{Game: "GTA 1", Title: "WLLC The Zone", Logo: "WLLC-The-Zone-Logo.webp", Kind: "music", Aliases: []string{"wllc", "thezone"}},
	{Game: "GTA 1", Title: "KGBH", Logo: "KGBH-GTA2-BuildingLogoTexture.webp", Kind: "music", Aliases: []string{"kgbh"}},

	// GTA 2
	{Game: "GTA 2", Title: "Futuro FM", Logo: "FuturoFM-GTA2-BuildingLogoTextureBig.webp", Kind: "music", Aliases: []string{"futuro", "futurofm"}},
	{Game: "GTA 2", Title: "Heavenly Radio", Logo: "HeavenlyRadio-GTA2-Logo.webp", Kind: "music", Aliases: []string{"heavenly", "heavenlyradio"}},

	// GTA III
	{Game: "GTA III", Title: "Double Clef FM", Logo: "DoubleClefFM-GTAIII-Logo.svg", Kind: "music", Aliases: []string{"doubleclef", "doublecleffm", "class"}},
	{Game: "GTA III", Title: "Flashback 95.6", Logo: "FlashbackFM-GTA3-logo.webp", Kind: "music", Aliases: []string{"flashback", "flashback956", "flashbackfm"}},
	{Game: "GTA III", Title: "K-Jah Radio", Logo: "KJahRadio-GTAIII-Logo.svg", Kind: "music", Aliases: []string{"kjah", "kjahradio"}},
	{Game: "GTA III", Title: "Lips 106", Logo: "Lips106.webp", Kind: "music", Aliases: []string{"lips", "lips106"}},
	{Game: "GTA III", Title: "MSX 98", Logo: "MSX98-GTALCS-Logo.webp", Kind: "music", Aliases: []string{"msx", "msx98"}},
	{Game: "GTA III", Title: "Rise FM", Logo: "RiseFM-GTAIII-Logo.webp", Kind: "music", Aliases: []string{"rise", "risefm"}},
	{Game: "GTA III", Title: "Orbit", Logo: "Orbit-GTAIII-Logo.webp", Kind: "music", Aliases: []string{"orbit"}},
	{Game: "GTA III", Title: "Chatterbox FM", Logo: "ChatterboxFM-GTAIII-Logo.svg", Kind: "talk", Aliases: []string{"chatterbox", "chatterboxfm"}},

	// GTA Vice City
	{Game: "GTA Vice City", Title: "Flash FM", Logo: "FlashFM.webp", Kind: "music", Aliases: []string{"flash", "flashfm"}},
	{Game: "GTA Vice City", Title: "V-Rock", Logo: "V-Rock-GTAVC-Logo.svg", Kind: "music", Aliases: []string{"vrok", "vrock"}},
	{Game: "GTA Vice City", Title: "Wave 103", Logo: "Wave103-GTAVC-Logo.svg", Kind: "music", Aliases: []string{"wave", "wave103"}},
	{Game: "GTA Vice City", Title: "Radio Espantoso", Logo: "RadioEspantoso-GTAVC-Logo.webp", Kind: "music", Aliases: []string{"espantoso", "radioespantoso"}},
	{Game: "GTA Vice City", Title: "Vice City FM", Logo: "ViceCityFM.webp", Kind: "music", Aliases: []string{"vicecityfm", "vicecity"}},
	{Game: "GTA Vice City", Title: "Emotion 98.3", Logo: "Emotion98.3-GTAVCS-Logo.webp", Kind: "music", Aliases: []string{"emotion", "emotion983"}},
	{Game: "GTA Vice City", Title: "VCPR", Logo: "ViceCityPublicRadio-GTAVC-Logo.svg", Kind: "talk", Aliases: []string{"vcpr"}},
	{Game: "GTA Vice City", Title: "VCFL", Logo: "VCFL-GTAVCS-Logo.svg", Kind: "music", Aliases: []string{"vcfl"}},

	// GTA Vice City Stories
	{Game: "GTA Vice City Stories", Title: "Flashback FM", Logo: "FlashbackFM-GTALCS-Logo.webp", Kind: "music", Aliases: []string{"flashback", "flashback956", "flashbackfm"}},
	{Game: "GTA Vice City Stories", Title: "Fresh FM", Logo: "FreshFM-GTAVCS-Logo.svg", Kind: "music", Aliases: []string{"fresh", "freshfm"}},
	{Game: "GTA Vice City Stories", Title: "Radio Espantoso", Logo: "RadioEspantoso-GTAVCS-Logo.webp", Kind: "music", Aliases: []string{"espantoso", "radioespantoso"}},
	{Game: "GTA Vice City Stories", Title: "Paradise FM", Logo: "ParadiseFM-GTAVCS-Logo.svg", Kind: "music", Aliases: []string{"paradise", "paradisefm"}},
	{Game: "GTA Vice City Stories", Title: "VCFL", Logo: "VCFL-GTAVCS-Logo.svg", Kind: "music", Aliases: []string{"vcfl"}},

	// GTA San Andreas
	{Game: "GTA San Andreas", Title: "Radio Los Santos", Logo: "RadioLosSantos-GTASA-Logo.webp", Kind: "music", Aliases: []string{"radiolossantos", "rls"}},
	{Game: "GTA San Andreas", Title: "Radio X", Logo: "RadioX-GTASA-Logo.webp", Kind: "music", Aliases: []string{"radiox"}},
	{Game: "GTA San Andreas", Title: "K-DST", Logo: "K-DST_Icon.webp", Kind: "music", Aliases: []string{"kdst"}},
	{Game: "GTA San Andreas", Title: "Bounce FM", Logo: "BounceFM-GTASA-Logo.webp", Kind: "music", Aliases: []string{"bounce", "bouncefm"}},
	{Game: "GTA San Andreas", Title: "SF-UR", Logo: "SFUR-GTASA-Logo.webp", Kind: "music", Aliases: []string{"sfur", "sfuradio"}},
	{Game: "GTA San Andreas", Title: "Master Sounds 98.3", Logo: "MasterSounds983-GTASA-Logo.webp", Kind: "music", Aliases: []string{"mastersounds", "mastersounds983"}},
	{Game: "GTA San Andreas", Title: "K-Jah West", Logo: "KJAHWest-GTASA-Logo.webp", Kind: "music", Aliases: []string{"kjahwest"}},
	{Game: "GTA San Andreas", Title: "CSR 103.9", Logo: "CSR1039-GTASA-Logo.webp", Kind: "music", Aliases: []string{"csr", "csr1039"}},
	{Game: "GTA San Andreas", Title: "WCTR", Logo: "WCTR-GTASA-Logo.webp", Kind: "talk", Aliases: []string{"wctr", "westcoasttalkradio"}},
	{Game: "GTA San Andreas", Title: "Playback FM", Logo: "PlaybackFM-GTASA-Logo.svg", Kind: "music", Aliases: []string{"playback", "playbackfm"}},
	{Game: "GTA San Andreas", Title: "K-Rose", Logo: "K-Rose-GTASA-Logo.svg", Kind: "music", Aliases: []string{"krose", "krrose"}},
	{Game: "GTA San Andreas", Title: "Dopealicious FM", Logo: "DopealiciousFM-GTASA-logo.webp", Kind: "music", Aliases: []string{"dopealicious", "dopealiciousfm"}},
	{Game: "GTA San Andreas", Title: "Tuff Gong", Logo: "Tuff_Gong.webp", Kind: "music", Aliases: []string{"tuffgong", "tuffgongradios"}},

	// GTA Liberty City Stories
	{Game: "GTA Liberty City Stories", Title: "K-Jah Radio", Logo: "K-JahRadio-GTALCS-Logo.svg", Kind: "music", Aliases: []string{"kjah", "kjahradio"}},
	{Game: "GTA Liberty City Stories", Title: "Flashback FM", Logo: "FlashbackFM-GTALCS-Logo.webp", Kind: "music", Aliases: []string{"flashback", "flashback956", "flashbackfm"}},
	{Game: "GTA Liberty City Stories", Title: "MSX 98", Logo: "MSX98-GTALCS-Logo.webp", Kind: "music", Aliases: []string{"msx", "msx98"}},
	{Game: "GTA Liberty City Stories", Title: "The Journey", Logo: "TheJourney.webp", Kind: "music", Aliases: []string{"thejourney", "journey"}},

	// GTA IV
	{Game: "GTA IV", Title: "Electro-Choc", Logo: "Electrochock.webp", Kind: "music", Aliases: []string{"electrochoc", "electrochocfm", "electrochock"}},
	{Game: "GTA IV", Title: "The Vibe 98.8", Logo: "TheVibe98.8.webp", Kind: "music", Aliases: []string{"vibe", "thevibe", "vibe988"}},
	{Game: "GTA IV", Title: "Los Santos Rock Radio", Logo: "Fusion-FM-Logo,_IV.webp", Kind: "music", Aliases: []string{"lsrr", "lossantosrockradio"}},
	{Game: "GTA IV", Title: "Jazz Nation Radio 108.5", Logo: "JazzNationRadio-GTAIV-Logo.webp", Kind: "music", Aliases: []string{"jnr", "jazznation", "jazznationradio"}},
	{Game: "GTA IV", Title: "K109 The Studio", Logo: "K109.webp", Kind: "music", Aliases: []string{"k109", "k109thestudio"}},
	{Game: "GTA IV", Title: "LCHC", Logo: "Lchc.webp", Kind: "talk", Aliases: []string{"lchc", "libertycityhardcore"}},
	{Game: "GTA IV", Title: "Liberty Rock Radio", Logo: "Liberty_Rock_Radio.webp", Kind: "music", Aliases: []string{"lrr", "libertyrockradio", "liberty_rock_radio"}},
	{Game: "GTA IV", Title: "Massive B Soundsystem", Logo: "MassiveBSoundsystem.webp", Kind: "music", Aliases: []string{"massiveb", "massivebsoundsystem"}},
	{Game: "GTA IV", Title: "Public Liberty Radio", Logo: "Public_Liberty_Radio.webp", Kind: "talk", Aliases: []string{"plr", "publiclibertyradio", "public_liberty_radio"}},
	{Game: "GTA IV", Title: "Radio Broker", Logo: "Radio_Broker.webp", Kind: "music", Aliases: []string{"radiobroker", "radio_broker"}},
	{Game: "GTA IV", Title: "RamJam FM", Logo: "RamJam_FM.webp", Kind: "music", Aliases: []string{"ramjam", "ramjamfm"}},
	{Game: "GTA IV", Title: "San Juan Sounds", Logo: "San_Juan_Sounds.webp", Kind: "music", Aliases: []string{"sanjuansounds", "sanjuansound"}},
	{Game: "GTA IV", Title: "Self-Actualization FM", Logo: "Self-Actualization_FM.webp", Kind: "music", Aliases: []string{"selfactualization", "selfactualizationfm"}},
	{Game: "GTA IV", Title: "The Beat 102.7", Logo: "The_Beat-GTAIV.webp", Kind: "music", Aliases: []string{"thebeat", "beat1027"}},
	{Game: "GTA IV", Title: "The Classics 104.1", Logo: "The_Classics-GTAIV.webp", Kind: "music", Aliases: []string{"theclassics", "classics1041"}},
	{Game: "GTA IV", Title: "Vladivostok FM", Logo: "VladivostokFM.webp", Kind: "music", Aliases: []string{"vladivostok", "vladivostokfm"}},
	{Game: "GTA IV", Title: "WKTT Talk Radio", Logo: "WKTTtalkradio.webp", Kind: "talk", Aliases: []string{"wktt", "wktttalkradio"}},
	{Game: "GTA IV", Title: "The Journey", Logo: "TheJourney.webp", Kind: "music", Aliases: []string{"thejourney", "journey"}},

	// GTA IV DLC / additional
	{Game: "GTA IV", Title: "Fever 105", Logo: "Fever_105.webp", Kind: "music", Aliases: []string{"fever", "fever105"}},
	{Game: "GTA IV", Title: "IF99", Logo: "IF99.webp", Kind: "music", Aliases: []string{"if99", "if99fm"}},
	{Game: "GTA IV", Title: "Game Radio", Logo: "GameRadio.webp", Kind: "music", Aliases: []string{"gameradio", "gameradiogta"}},
	{Game: "GTA IV", Title: "Independence FM", Logo: "IndependenceFM.svg", Kind: "music", Aliases: []string{"independence", "independencefm"}},
	{Game: "GTA IV", Title: "Liberty FM", Logo: "Libertyfm.webp", Kind: "music", Aliases: []string{"libertyfm", "liberty"}},
	{Game: "GTA IV", Title: "Liberty Soul FM", Logo: "Libertysoulfm.webp", Kind: "music", Aliases: []string{"libertysoulfm", "libertysoul"}},
	{Game: "GTA IV", Title: "Radio Del Mundo", Logo: "RadioDelMundo.webp", Kind: "music", Aliases: []string{"radiodelmundo", "radiodelmundo"}},

	// GTA IV talk
	{Game: "GTA IV", Title: "WKTT Talk Radio", Logo: "WKTTtalkradio.webp", Kind: "talk", Aliases: []string{"wktt", "wktttalkradio"}},

	// GTA VCS talk
	{Game: "GTA Vice City Stories", Title: "Vice City Public Radio", Logo: "ViceCityPublicRadio-GTAVC-Logo.svg", Kind: "talk", Aliases: []string{"vcpr", "vicecitypublicradio"}},

	// GTA IV additional talk
	{Game: "GTA IV", Title: "WKTT Talk Radio", Logo: "WKTTtalkradio.webp", Kind: "talk", Aliases: []string{"wktt", "wktttalkradio"}},

	// Additional
	{Game: "GTA IV", Title: "Head Radio", Logo: "Head_Radio.webp", Kind: "music", Aliases: []string{"headradio", "head"}},
	{Game: "GTA IV", Title: "Wildstyle Pirate Radio", Logo: "WildstylePirateRadio.webp", Kind: "music", Aliases: []string{"wildstyle", "wildstylepirateradio"}},
	{Game: "GTA IV", Title: "WLLC The Zone", Logo: "WLLC-The-Zone-Logo.webp", Kind: "music", Aliases: []string{"wllc", "thezone"}},

	// GTA VCS additional
	{Game: "GTA Vice City Stories", Title: "Vice City FM", Logo: "ViceCityFM.webp", Kind: "music", Aliases: []string{"vicecityfm", "vicecity"}},
	{Game: "GTA Vice City Stories", Title: "Radio Del Mundo", Logo: "RadioDelMundo.webp", Kind: "music", Aliases: []string{"radiodelmundo", "radiodelmundo"}},

	// GTA LCS additional
	{Game: "GTA Liberty City Stories", Title: "Radio Del Mundo", Logo: "RadioDelMundo.webp", Kind: "music", Aliases: []string{"radiodelmundo"}},
	// Additional missing entries
	{Game: "GTA III", Title: "Head Radio", Logo: "HeadRadio-GTAIII-BuildingLogoTexture.webp", Kind: "music", Aliases: []string{"head", "headradio"}},
	{Game: "GTA Vice City", Title: "Wildstyle Pirate Radio", Logo: "WildstylePirateRadio.webp", Kind: "music", Aliases: []string{"wildstyle", "wildstylepirateradio"}},
	{Game: "GTA Vice City", Title: "K-CHAT", Logo: "", Kind: "talk", Aliases: []string{"kchat"}},
	{Game: "GTA Liberty City Stories", Title: "Double Clef FM", Logo: "DoubleClefFM-GTALCS-Logo.svg", Kind: "music", Aliases: []string{"doubleclef", "doublecleffm"}},
	{Game: "GTA Liberty City Stories", Title: "Head Radio", Logo: "Head_Radio.webp", Kind: "music", Aliases: []string{"head", "headradio"}},
	{Game: "GTA Liberty City Stories", Title: "Liberty FM", Logo: "Libertyfm.webp", Kind: "music", Aliases: []string{"libertyfm", "liberty"}},
	{Game: "GTA Liberty City Stories", Title: "Lips 106", Logo: "Lips106.webp", Kind: "music", Aliases: []string{"lips", "lips106"}},
	{Game: "GTA Liberty City Stories", Title: "LCFR", Logo: "", Kind: "talk", Aliases: []string{"lcfr"}},
	{Game: "GTA Vice City Stories", Title: "Emotion 98.3", Logo: "Emotion98.3-GTAVCS-Logo.webp", Kind: "music", Aliases: []string{"emotion", "emotion983"}},
	{Game: "GTA Vice City Stories", Title: "V-Rock", Logo: "V-Rock-GTAVC-Logo.svg", Kind: "music", Aliases: []string{"vrok", "vrock"}},
	{Game: "GTA Vice City Stories", Title: "Wave 103", Logo: "Wave103-GTAVC-Logo.svg", Kind: "music", Aliases: []string{"wave", "wave103"}},
	{Game: "GTA Vice City Stories", Title: "Flash FM", Logo: "FlashFM.webp", Kind: "music", Aliases: []string{"flash", "flashfm"}},
	{Game: "GTA San Andreas", Title: "Adverts", Logo: "", Kind: "adverts", Aliases: []string{"adverts"}},
	{Game: "GTA IV", Title: "GTA IV Radio Commercials", Logo: "", Kind: "adverts", Aliases: []string{"gtaivradiocommercials", "commercials"}},
}

// FindLegacyStation finds a station in the catalog.
func FindLegacyStation(game, fileName string) (LegacyStation, bool) {
	key := normalizeKey(fileName)
	// exact match with game
	for _, st := range LegacyCatalog {
		if st.Game == game {
			for _, a := range st.Aliases {
				if a == key {
					return st, true
				}
			}
		}
	}
	// GTA Classics: search all
	if game == "GTA Classics" {
		for _, st := range LegacyCatalog {
			for _, a := range st.Aliases {
				if a == key {
					return st, true
				}
			}
		}
		// partial match
		for _, st := range LegacyCatalog {
			for _, a := range st.Aliases {
				if strings.Contains(key, a) || strings.Contains(a, key) {
					return st, true
				}
			}
		}
	}
	return LegacyStation{}, false
}

// init fills the Genre of every catalog entry (GTA 1-IV) via detectGenre.
func init() {
	for i := range LegacyCatalog {
		if LegacyCatalog[i].Genre == "" {
			LegacyCatalog[i].Genre = detectGenre(LegacyCatalog[i].Title, LegacyCatalog[i].Kind)
		}
	}
}

// ScanLegacyDirectory scans a directory recursively for audio files and returns
// legacy channel entries matched against the catalog.
func ScanLegacyDirectory(root string) []LegacyFile {
	var results []LegacyFile
	audioExts := map[string]bool{".opus": true, ".ogg": true, ".mp3": true, ".flac": true, ".wav": true, ".m4a": true, ".aac": true}
	filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(path))
		if !audioExts[ext] {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		game := detectGame(rel)
		base := filepath.Base(path)
		logo := ""
			// check for logo next to audio file
			for _, le := range []string{".png", ".webp", ".jpg", ".svg"} {
				sidecar := strings.TrimSuffix(path, ext) + le
				if info, err := os.Stat(sidecar); err == nil && !info.IsDir() {
					logo = "/legacy-stream/" + filepath.ToSlash(filepath.Join(filepath.Dir(rel), filepath.Base(sidecar)))
					break
				}
			}
		// check catalog match
		st, ok := FindLegacyStation(game, base)
		if ok {
			title := st.Title
			kind := st.Kind
			if st.Logo != "" {
				logo = "/logos/" + st.Logo
			}
			if logo == "" {
				if l := findLogoForStation(title); l != "" {
					logo = l
				}
			}
			// last-resort fallback for games without per-station artwork
			if logo == "" {
				lowerRel := strings.ToLower(rel)
				if game == "GTA 1" || game == "GTA Classics" {
					logo = "/logos/wiki/Logo-GTA.png"
				} else if strings.Contains(lowerRel, "london") {
					logo = "/logos/wiki/Logo-GTALondon.png"
				}
			}
			results = append(results, LegacyFile{RelPath: rel, Key: base, Game: game, Title: title, Logo: logo, Kind: kind, Genre: st.Genre})
		} else {
			if logo == "" {
				if l := findLogoForStation(strings.TrimSuffix(base, ext)); l != "" {
					logo = l
				}
			}
			results = append(results, LegacyFile{RelPath: rel, Key: base, Game: game, Title: strings.TrimSuffix(base, ext), Logo: logo, Kind: "music", Genre: detectGenre(strings.TrimSuffix(base, ext), "music")})
		}
		return nil
	})
	return results
}

// deterministic bed selection (reuse)
func bedIndex(stationName string, n int) int {
	if n == 0 {
		return 0
	}
	h := fnv.New32a()
	h.Write([]byte(stationName + ":" + timeNowMinute()))
	return int(h.Sum32()) % n
}

func timeNowMinute() string {
	return time.Now().Format("2006-01-02 15:04")
}