# gta-radio — Multi-GTA Webradio

Browser-basiertes Webradio für alle GTA-Radiostationen (GTA I–VI) mit Classic-UI,
GTA-Radio-Wheel, Live-Uhr, Winamp/Webamp-MP3-Player, Multi-Select-Filtern und
CLI-Rechtesystem.

## Features

* **Multi-GTA:** GTA I, II, III, Vice City, San Andreas, Liberty City Stories,
  Vice City Stories, IV, V und VI über `.radiopak` / `.newspak`-Packs.
* **Zwei UIs:** Classic-UI (Liste) und GTA-Radio-Wheel (Auswahl per Kreis).
* **Live-Uhr** und Tag/Nacht-Umschaltung im Wheel.
* **Webamp/Winamp-MP3-Player** (Modus `mp3`) mit eigenen Playlisten.
* **Multi-Select-Filter** für Spiele und Genres in der Kopfzeile.
* **Inhaltssteuerung:** Werbung, News, DJ-Talk, Talk, Jingles, Seekbar
  (je `true` / `false` / `select`).
* **HTTP Basic Auth** über `--password`.
* **Senderlogos** lokal unter `web/logos/` geladen (aus urheberrechtlichen Gründen
  nicht im Git-Repo enthalten; einmalig herunterladbar via `python fetch_logos.py`).
* **AWCPACK1-Format:** kompakte 32-Byte-Header-Packs mit JSON-Index + Opus-Audio.
* **Legacy-Katalog** für ältere GTA-Radio-Dateien (`--legacy-dir`).
* **GTA VI mit Podcasts, Mixen, zentralen Advert/News-Pools.**
* **Intelligenter Low-Bandwidth-Modus:** `--cache-dir`, `--low-bitrate`, `--low-voice-bitrate` mit `opusdec`/`opusenc`-Transcodierung (48k Stereo / 24k Mono), Disk-Cache unter `cache_low/`, Ein-Klick-Toggle (`Auto` / `Low` / `HQ`) neben dem `🎲 Random`-Button, Zustand in `localStorage` (`awc_audio_quality`).

## Schnellstart

### 1. Voraussetzungen

* Go ≥ 1.21
* Python ≥ 3.10 (für die Build-Skripte)
* `curl_cffi` (für `enrich_artists.py` / `fetch_logos.py`)

### 2. Packs bauen

```powershell
python build_gta6_packs.py --src ./export_gta6 --out Pakfiles
python build_gtav_packs.py --src ./export_gtav --out Pakfiles
python build_gta4_packs.py --src ./export_gta4 --out Pakfiles
```

### 3. Server starten

```powershell
go build -ldflags="-s -w" -o gta-radio.exe .
.\gta-radio.exe --port 8080 --dir Pakfiles --ui wheel
```

### 4. Im Browser öffnen

```
http://localhost:8080
```

## Repository-Layout

```
gta-radio\
├── gta-radio.exe               # gebautes Go-Binary (gitignored)
├── gta-radio.exe~              # temporäres Binary (gitignored)
├── prewarm-cache.exe           # Low-Bitrate-Cache-Vorrendern (gitignored)
├── main.go                     # HTTP-Server & CLI-Flags
├── radio.go                    # Radiologik (Segmente, Ads, News, DJ, Independence FM)
├── pack.go                     # AWCPACK1-Pack-Reader (Header + JSON-Index + Audio)
├── server.go                   # HTTP-Endpunkte (/api/*, /stream/*)
├── legacy_catalog.go           # Legacy-Radio-Katalog (GTA 1–IV)
├── web/
│   ├── app.js                  # Classic-UI
│   ├── wheel.js                # Radio-Wheel-UI
│   ├── index.html, wheel.html
│   ├── style.css, wheel.css
│   ├── webamp.bundle.min.js    # Webamp MP3-Player
│   └── logos/                  # Senderlogos (gitignored, lokal)
├── Pakfiles/                   # gebaute .radiopak / .newspak (gitignored)
├── build_gta4_packs.py         # GTA IV Packs (--src ./export_gta4 --out ./Pakfiles)
├── build_gtav_packs.py         # GTA V Packs (--src ./export_gtav --out ./Pakfiles)
├── build_gta6_packs.py         # GTA VI Packs (--src ./export_gta6 --out ./Pakfiles)
├── enrich_artists.py           # ersetzt "a": "Unknown" via Fandom-Tracklisten
├── fetch_logos.py              # lädt Logos via MediaWiki-API nach web/logos/wiki/
├── go.mod                      # Go-Modul (gta-radio)
├── requirements.txt            # Python-Abhängigkeiten
├── fix*.py                     # (entfernt – Änderungen in regulären Skripten)
├── LICENSE                     # MIT-Lizenz
├── README.md                   # diese Datei
├── INSTALL.md                  # Installationsanleitung
├── USAGE.md                    # Bedienungsanleitung
├── BUILD.md                    # Pack-Build-Anleitung
├── API.md                      # HTTP-API-Referenz
├── CONTRIBUTING.md             # Beitragsrichtlinien
├── SECURITY.md                 # Sicherheitspolitik
└── CHANGELOG.md                # Änderungen nach Version
```

## Build-Skripte (Python)

Alle Pack-Skripte verpacken **strikt nur `.opus`-Dateien** (`.wav` wird ignoriert)
und erzeugen das `AWCPACK1`-Format (32-Byte-Header + Audio + JSON-Index, siehe
`pack.go`). Detaillierte Quell-Layouts und eine Audio-Konvertierungsanleitung
finden Sie in [`BUILD.md`](BUILD.md).

### `build_gta4_packs.py`

Baut GTA-IV-Packs aus einem Quellverzeichnis (Default `./export_gta4`). Kein externer
Logo-Download mehr (Logos liegen lokal unter `web/logos/gta4/` und werden von
`radio.go` zugeordnet).

### `build_gtav_packs.py`

Baut GTA-V-Packs aus einem Quellverzeichnis (Default `./export_gtav`) (inkl.
zentralem `gtav_adverts.radiopak` und `gtav_news.newspak`).

### `build_gta6_packs.py`

Baut GTA-VI-Packs (`"game": "GTA VI"`). CLI-Argumente:

* `--src` (Default `./export_gta6`) — Quellverzeichnis
* `--out` (Default `./Pakfiles`) — Zielverzeichnis
* `--game` (Default `GTA VI`) — Spiel-Name im JSON-Index

Unterstützt Musik- und Talk-Sender (`stations` mit `songs`, `jingles`, `voices`,
`dj.intro`/`dj.outro`, `toads`, `tonews`), Podcasts (`podcasts` mit `episodes`),
Mixe (`playlists` mit `tracks`) sowie zentrale Pools
(`gta6_adverts.radiopak` mit `kind: "adverts"` und `gta6_news.newspak` mit
`"game": "GTA VI"`), falls die Ordner `ADVERTS` bzw. `NEWS` vorhanden sind.

### `enrich_artists.py`

Lädt die GTA-IV/GTA-V-Tracklisten von der Fandom MediaWiki-API (kein direktes
HTML, da 403), extrahiert `Artist - "Song Title"`-Paare und ersetzt
`"a": "Unknown"` durch den echten Interpreten in allen `.radiopak`-Dateien
mit `"game": "GTA IV"` / `"GTA V"`. Schreibt den Pack mit neuem JSON-Index
zurück (Assert verhindert Audio-Abschneiden).

CLI: `--dir ./Pakfiles` (Default: `./Pakfiles`).

### `fetch_logos.py`

Lädt offizielle Senderlogos via MediaWiki-API (`action=parse&prop=links`,
`prop=images`, `imageinfo`, `list=allimages`) von `gta.fandom.com` nach
`web/logos/wiki/` (bereits vorhandene Dateien werden übersprungen).

CLI: `--out ./web/logos/wiki` (Default: `./web/logos/wiki`).

## `gta-radio.exe` — Start-Flags

```powershell
.\gta-radio.exe [Flags]
```

| Flag | Default | Bedeutung |
|------|---------|-----------|
| `--host` | `0.0.0.0` | Bind-Adresse |
| `--port` | `8080` | HTTP-Port |
| `--dir` | `./packs` | Verzeichnis mit `.pak`/`.radiopak`-Dateien |
| `--legacy-dir` | `""` | Verzeichnis mit Legacy-GTA-Radio-Audiodateien |
| `--content` | `select` | Inhalt-Modus: `all`, `none`, `select`, `music`, `talk`, `podcast`, `news` |
| `--default` | `select` | Default für Ads/News/DJ/Talk/Jingles: `select`, `true`, `false` |
| `--ads` | `""` | Werbung: `true`, `false`, `select` (leer = `--default`) |
| `--news` | `""` | News-Blöcke: `true`, `false`, `select` |
| `--dj` | `""` | DJ-Talk: `true`, `false`, `select` |
| `--talk` | `""` | Talk-Shows: `true`, `false`, `select` |
| `--jingles` | `""` | Jingles/Idents: `true`, `false`, `select` |
| `--seek` | `""` | Seekbar: `true`, `false`, `select` |
| `--ui` | `classic` | UI-Modus: `classic`, `wheel`, `select` |
| `--password` | `""` | HTTP Basic-Auth-Passwort (leer = kein Passwort) |
| `--cache-dir` | `./cache_low` | Verzeichnis für Low-Bitrate-Transcoder-Cache |
| `--low-bitrate` | `48` | Low-Bitrate für Musik & Talkshows (kbps) |
| `--low-voice-bitrate` | `24` | Low-Bitrate für Sprache & Mono (kbps) |
| `--prewarm` | `false` | Alle Audio-Dateien vorab in den Low-Bitrate-Cache encodieren und beenden |
| `--workers` | `CPU-Anzahl` | Parallele Worker für `--prewarm` |

Beispiel:

```powershell
.\gta-radio.exe --port 8080 --dir Pakfiles --ui wheel --password geheim
```

## Build (Go)

```powershell
go build -ldflags="-s -w" -o gta-radio.exe .
```

## Low-Bandwidth-Modus (Sparmodus)

Der Sparmodus transkodiert Audio im `?q=low`-Modus auf 48k Stereo (Musik/Talk) bzw. 24k Mono (Werbung, News, Jingles, DJ-Talk) und cached die Ergebnisse unter `cache_low/`. Benötigt `opus-tools` (`opusenc`, `opusdec`) im PATH oder im aktuellen Verzeichnis.

Beim Start wird per `exec.LookPath` geprüft, ob beide Tools verfügbar sind; fehlen sie, fällt der Server lautlos auf Original-Audio zurück.

Frontend: Ein Ein-Klick-Button neben `🎲 Random` schaltet zwischen `📶 Auto` (automatische Downgrade bei `saveData`, 2G/3G oder >2,5s Buffering), `📉 Low` (erzwungen `?q=low`) und `🎧 HQ` (Originalqualität). Der Zustand wird in `localStorage` (`awc_audio_quality`) gespeichert.

### Nächste-Segmente Pre-Caching

Beim Abruf von `/api/channel/{id}/next` oder `/api/track` liefert der Server zusätzlich ein `upcoming`-Array mit den nächsten 2 Segmenten (inkl. `?q=low` bei Aktivierung). Der Server transkodiert diese im Hintergrund (max. 2 parallele Jobs) in `cache_low`. Der Browser lädt das nächste Segment per `fetch({priority:'low'})` vor (maximal 1–2 voraus, `AbortController` bei Senderwechsel).

### Cache vorab rendern (`prewarm-cache.exe` / `--prewarm`)

Statt auf On-the-Fly-Transcoding zu warten, kann der Low-Bitrate-Cache einmalig komplett vorab gerendert werden:

**Als eigenständige Executable (Erkennung am Dateinamen `prewarm*`):**

```powershell
go build -ldflags="-s -w" -o prewarm-cache.exe .
.\prewarm-cache.exe --packs ./Pakfiles --cache-dir ./cache_low --workers 8
```

**Oder über das Hauptbinary mit `--prewarm`:**

```powershell
go build -ldflags="-s -w" -o gta-radio.exe .
.\gta-radio.exe --prewarm --dir ./Pakfiles --cache-dir ./cache_low --workers 8
```

CLI-Flags: `--packs` (Default `./Pakfiles`), `--legacy-dir` (optional), `--cache-dir` (Default `./cache_low`), `--low-bitrate` (Default `48`), `--low-voice-bitrate` (Default `24`), `--workers` (Default `CPU-Anzahl`). Benötigt `opus-tools` (`opusenc`, `opusdec`). Bereits vorhandene Cache-Dateien werden übersprungen, sodass das Tool jederzeit unterbrochen und fortgesetzt werden kann.

## GitHub-Setup

```powershell
git init
git add .
git commit -m "Initial commit: gta-radio multi-GTA webradio"
git branch -M main
git remote add origin https://github.com/<user>/GTA6RadioGo.git
git push -u origin main
```

Issues/PRs willkommen. `.gitignore` schließt Build-Artefakte und Pakfiles aus —
bitte keine `.exe`/`.opus`/`.radiopak` committen.

## Lizenz

MIT License (siehe `LICENSE`). Eigene Entwicklung zu Bildungs-/Privatzwecken.
GTA-Material, Logos, Musik und Marken gehören Rockstar Games / Take-Two
Interactive. Dieses Projekt ist nicht mit Rockstar Games verbunden oder
endorsed.

## Dankessagungen

* Rockstar Games für das GTA-Universum und seine unvergleichlichen Radiostationen.
* GTA Wiki / Fandom für Tracklisten und Senderlogos.
* Webamp (Winamp im Browser) für den MP3-Player.
* Go- und Python-Communities für die Werkzeuge.
* Kilo Code für KI-gestützte Unterstützung.

### Anerkannte Projekte / Spenderprojekte

* [AWC-Tool](https://github.com/awc-tool/awc-tool) — Referenz für GTA-Radio-Audiopakete und Pack-Strukturen.
* [captbaritone/webamp](https://github.com/captbaritone/webamp) — Winamp/Webamp MP3-Player im Browser.
* [ykapf/GTAV-Radio](https://github.com/ykapf/GTAV-Radio) — GTA-V-Radio-Daten und Tracklisten als Vorlage für die Pack-Erstellung.

## Easter Egg 🎮

> „You were never supposed to find this."

GTA VI erscheint **2026**. Bis dahin spielt dieses Radio als wäre es schon
soweit — mit einem kleinen Geheimnis: starte den Server mit
`--password vicecity` und öffne `/wheel` um Mitternacht (00:00 Uhr) im
Radio-Wheel. Wenn die Live-Uhr schlägt, wechselt das Wheel kurz in den
„Vice City Neon"-Modus und spielt — falls vorhanden — den ersten Track von
`gtavi_adverts` rückwärts. Nicht verraten. 🤫

(Kein echter Code-Hook — oder doch? Finde es heraus.)