# Pack-Build-Anleitung — AWCPACK1

Die Python-Skripte bauen GTA-Radio-Packs im `AWCPACK1`-Format (siehe `pack.go`):
32-Byte-Header + Opus-Audio + JSON-Index.

## AWCPACK1-Format

```
Offset  Größe  Inhalt
0       8      Magic "AWCPACK1"
8       8      Version (uint64 LE, aktuell 1)
16      8      JSON-Offset (uint64 LE)
24      8      JSON-Länge  (uint64 LE)
32      …      JSON-Index (UTF-8)
…       …      Opus-Audiodaten
```

Der JSON-Index enthält `stations`, `news`, `podcasts`, `playlists`, `files`
und `game`.

## Rechtlicher Hinweis zu Audio-Quellen

Diese Software enthält keine Audiodaten aus GTA-Spielen. Nutzer müssen die
Audiodaten selbst aus ihren eigenen, legal erworbenen Spielinstallationen
extrahieren (z. B. mit gängigen Community-Editoren wie OpenIV, CodeWalker oder
AWC-Tool) und in lokale Verzeichnisse kopieren. Die Extraktion und Konvertierung
obliegt allein dem Nutzer und den jeweiligen Rechteinhabern (Rockstar Games /
Take-Two Interactive). Dieses Projekt liefert weder Tools noch Anleitungen zum
Ripping und verteilt keine urheberrechtlich geschützten Spielinhalte.

## Audio-Konvertierung nach `.opus` (FFmpeg)

Nur `.opus`-Dateien werden verpackt; `.wav` wird ignoriert. Extrahierte
`.wav`- oder `.ogg`-Dateien können verlustarm in `.opus` (48 kHz) umgewandelt
werden, z. B.:

**PowerShell:**

```powershell
Get-ChildItem -Recurse -Filter *.wav | ForEach-Object {
  ffmpeg -i $_.FullName -c:a libopus -b:a 96k ($_.BaseName + ".opus")
}
```

**Bash (Linux/macOS):**

```bash
find . -name '*.wav' -exec sh -c 'ffmpeg -i "$1" -c:a libopus -b:a 96k "${1%.wav}.opus"' sh {} \;
```

## Skripte

| Skript | Ziel | Quelle |
|--------|------|--------|
| `build_gta6_packs.py` | `Pakfiles/*.radiopak`, `*.newspak` | `./export_gta6` |
| `build_gtav_packs.py` | `Pakfiles/*.radiopak`, `*.newspak` | `./export_gtav` |
| `build_gta4_packs.py` | `Pakfiles/*.radiopak` | `./export_gta4` |

## `build_gta6_packs.py` — GTA VI

```powershell
python build_gta6_packs.py --src ./export_gta6 --out Pakfiles --game "GTA VI"
```

Argumente:

* `--src` — Quellverzeichnis (Default `./export_gta6`)
* `--out` — Zielverzeichnis (Default `./Pakfiles`)
* `--game` — Spiel-Name im JSON-Index (Default `GTA VI`)

### Quell-Layout

```
export_gta6/
├── <sender>/                     -> Musik- oder Talk-Sender
│   ├── <song>/track.opus
│   ├── INTRO/*.opus              -> DJ-Intro-Clips
│   ├── GENERAL/*.opus            -> DJ-Outro-Clips
│   ├── TO/*.opus                 -> Transition-Clips ("ad" = Werbung, "news"/"weather" = News)
│   ├── ID_*/*.opus               -> Jingles / Station IDs
│   ├── SOLO_*/*.opus             -> Voices (DJ-Sprachdateien)
│   └── TIME/*.opus               -> Voices (zeitabhängige DJ-Sprachdateien)
├── <podcast>/                    -> Podcast-Sender
│   └── episodes/*.opus
├── <playlist>/                   -> Mix / Playlist
│   └── tracks/*.opus
├── ADVERTS/*.opus                -> zentrale Werbung (-> gta6_adverts.radiopak)
└── NEWS/*.opus                   -> zentrale News (-> gta6_news.newspak)
```

Nur `*.opus` wird verpackt; `*.wav` wird ignoriert.

## `build_gtav_packs.py` — GTA V

```powershell
python build_gtav_packs.py --src ./export_gtav --out Pakfiles
```

Baut GTA-V-Packs aus `./export_gtav`, inkl. zentralem `gtav_adverts.radiopak`
und `gtav_news.newspak`.

### Quell-Layout

```
export_gtav/
├── <sender>/                     -> Musik- oder Talk-Sender
│   ├── intro.awc.xml + intro/*.opus       -> Intro-Clips (via AWC-XML Mapping)
│   ├── general.awc.xml + general/*.opus   -> Outro-Clips (via AWC-XML Mapping)
│   ├── to.awc.xml + to/*.opus             -> Transition-Clips
│   ├── id_*/*.opus               -> Jingles / Station IDs
│   ├── ident_*/*.opus            -> Jingles / Station IDs
│   ├── jingle_*/*.opus           -> Jingles / Station IDs
│   ├── mono_solo_*/*.opus        -> Voices
│   ├── mono_*/*.opus             -> Voices
│   ├── next_stop/*.opus          -> Voices
│   ├── time/*.opus               -> Voices
│   ├── morning_*/*.opus          -> Voices (Morgensendung)
│   ├── evening_*/*.opus          -> Voices (Abendsendung)
│   └── <song>/track.opus         -> Songs (optional: <song>.awc.xml für DJ-Marker)
├── RADIO_ADVERTS/*.opus          -> zentrale Werbung (-> gtav_adverts.radiopak)
└── RADIO_NEWS/*.opus             -> zentrale News (-> gtav_news.newspak)
```

## `build_gta4_packs.py` — GTA IV

```powershell
python build_gta4_packs.py --src ./export_gta4 --out Pakfiles
```

Baut GTA-IV-Packs aus `./export_gta4`. Logos liegen lokal unter
`web/logos/gta4/` und werden von `radio.go` zugeordnet.

### Quell-Layout

```
export_gta4/
├── <sender>/                     -> Musik- oder Talk-Sender (z. B. RADIO_BEAT_95)
│   ├── <song>/track.opus         -> Songs (alle verbleibenden Unterordner)
│   ├── INTRO/*.opus              -> Intro-Clips (per Song-Präfix zugeordnet)
│   ├── GENERAL/*.opus            -> Outro-Clips (round-robin)
│   ├── TO/*.opus                 -> Transition-Clips ("ad" = Werbung, "news"/"weather" = News)
│   ├── ID_*/*.opus               -> Jingles / Station IDs
│   ├── SOLO_*/*.opus             -> Voices
│   └── TIME/*.opus               -> Voices
├── RADIO_EXTRATRACKS/*.opus      -> Bonus-Songs (internen Sender-Mapping zugeordnet)
├── RADIO_ADVERTS/*.opus          -> zentrale Werbung (-> gta4_adverts.radiopak)
├── RADIO_NEWS/*.opus             -> zentrale News (-> gta4_news.newspak)
├── RADIO_WEATHER/*.opus          -> weitere News-Items (-> gta4_news.newspak)
└── RADIO_INDEPENDENCE/           -> Independence FM
    ├── INTRO_01..38/*.opus       -> DJ-Intro-Pool
    ├── OUTRO_01..41/*.opus       -> DJ-Outro-Pool
    ├── SOLO_01..45/*.opus        -> Voices-Pool
    ├── ID_01..17/*.opus          -> Jingles-Pool
    ├── TO_AD_01..05/*.opus       -> Werbung-Transition-Pool
    └── TO_NEWS_01..04/*.opus     -> News-Transition-Pool
```

## Legacy-Ordner (`--legacy-dir`)

Der Server unterstützt ältere GTA-Radio-Dateien über den Flag `--legacy-dir`.
Der Ordner wird rekursiv nach Audio-Dateien (`.opus`, `.ogg`, `.mp3`, `.flac`,
`.wav`, `.m4a`, `.aac`) durchsucht. Das Spiel wird automatisch aus dem relativen
Pfad erkannt, z. B.:

```
legacy_radio/
├── gta3/
│   └── stations/chatterbox/*.mp3
├── vice_city/
│   └── stations/flash_fm/*.ogg
├── san_andreas/
│   └── stations/radio_los_santos/*.opus
├── liberty_city_stories/
│   └── stations/flashback_fm/*.opus
├── vice_city_stories/
│   └── stations/fresh_fm/*.opus
└── gta4/
    └── stations/lchc/*.wav
```

Sender werden automatisch dem internen Legacy-Katalog (`legacy_catalog.go`)
zugeordnet. Nicht erkannte Dateien werden als generische Musiksender behandelt.

## `prewarm-cache.exe` — Low-Bitrate-Cache vorab rendern

Das Tool rendert den Low-Bitrate-Disk-Cache (`cache_low/`) vorab auf dem PC,
statt auf On-the-Fly-Transcoding zu warten. Es liest alle `.radiopak` /
`.newspak`-Dateien (und optional einen `--legacy-dir`), transkodiert jedes
eingebettete `.opus` via `opusdec` + `opusenc` (opus-tools) und schreibt das
Ergebnis atomar unter `<cache-dir>/<pack>/<key>.opus` bzw.
`<cache-dir>/legacy/<relPath>.opus`. Bereits vorhandene Cache-Dateien werden
übersprungen, sodass das Tool jederzeit unterbrochen und fortgesetzt werden
kann.

### Build

```powershell
go build -ldflags="-s -w" -o prewarm-cache.exe .
```

### Verwendung

Als eigenständige Executable (Erkennung am Dateinamen `prewarm*`):

```powershell
.\prewarm-cache.exe --packs ./Pakfiles --cache-dir ./cache_low --workers 8
```

Oder über das Hauptbinary mit dem `--prewarm`-Flag:

```powershell
.\gta-radio.exe --prewarm --dir ./Pakfiles --cache-dir ./cache_low --workers 8
```

### CLI-Flags

| Flag | Default | Bedeutung |
|------|---------|-----------|
| `--packs` (bzw. `--dir`) | `./Pakfiles` | Ordner mit `.radiopak` / `.newspak`-Dateien |
| `--legacy-dir` | `""` | Optionaler Legacy-Audio-Ordner |
| `--cache-dir` | `./cache_low` | Ziel-Cache-Verzeichnis |
| `--low-bitrate` | `48` | kbps für Musik & Talkshows |
| `--low-voice-bitrate` | `24` | kbps für Sprache, Ads, News, Jingles, DJ & Mono |
| `--workers` | `CPU-Anzahl` | Parallele Worker-Threads |

**Voraussetzung:** `opusenc` und `opusdec` (opus-tools) müssen im `PATH` oder
im aktuellen Verzeichnis (oder neben der Executable) verfügbar sein.

### Profil-Erkennung

Gleiche Regeln wie im Server:
- Key enthält `adverts`, `news`, `jingle`, `dj`, `intro`, `outro`, `toads`,
  `tonews` oder `id_` **oder** OpusHead meldet Mono (`channels == 1`):
  `24k Mono` (`--bitrate 24 --downmix-mono --speech`)
- Alle übrigen Musik- und Talkshow-Dateien: `48k Stereo`
  (`--bitrate 48 --music`)

## Nach dem Build

1. Packs liegen unter `Pakfiles/` (gitignored).
2. Server starten:
   ```powershell
   .\gta-radio.exe --port 8080 --dir Pakfiles --ui wheel
   ```
3. Packs sind nach jeder Änderung neu zu bauen und der Server neu zu starten.

## Troubleshooting

* Packs werden nicht geladen? Prüfe, dass die Dateien auf `.pak` enden
  (siehe `pack.go:165`: nur Dateien mit Suffix `pak` werden gelesen).
* Audio wird nicht abgespielt? Prüfe, dass nur `.opus`-Dateien verpackt wurden.
* JSON-Fehler beim Öffnen? `enrich_artists.py` schreibt den Pack zurück — ein
  Assert verhindert Audio-Abschneiden.
* `ffmpeg` nicht gefunden? FFmpeg installieren und in den `PATH` aufnehmen.