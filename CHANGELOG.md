# Changelog — gta-radio Multi-GTA Webradio

## [Unreleased]

### Added
* `INSTALL.md`, `USAGE.md`, `BUILD.md`, `API.md`, `CONTRIBUTING.md`, `SECURITY.md`, `CHANGELOG.md` hinzugefügt
* `README.md` vollständig überarbeitet (deutsch)
* `LICENSE` um GTA-Material-Hinweis ergänzt
* Easter Egg: `--password vicecity` + `/wheel` um Mitternacht → Vice City Neon Modus

### Changed
* Alle Dokumentation auf Deutsch vereinheitlicht
* Build-Skripte dokumentieren striktes `.opus`-Only-Verpacken
* `web/logos/` als lokal, nicht via Fandom geladen dokumentiert

## [1.0.0] — 2026-12-24

### Added
* Go-HTTP-Server (`main.go`, `server.go`, `radio.go`, `pack.go`, `legacy_catalog.go`)
* Zwei UIs: Classic (`index.html`, `app.js`) und Wheel (`wheel.html`, `wheel.js`)
* Webamp/Winamp-MP3-Player (`webamp.bundle.min.js`)
* AWCPACK1-Pack-Format (32-Byte-Header + JSON-Index + Opus)
* Legacy-Katalog GTA 1–IV (`legacy_catalog.go`)
* Python-Build-Skripte: `build_gta4_packs.py`, `build_gtav_packs.py`, `build_gta6_packs.py`
* `enrich_artists.py` (Fandom-Tracklisten), `fetch_logos.py` (MediaWiki-API)
* Inhaltssteuerung: Ads, News, DJ, Talk, Jingles, Seekbar (`true`/`false`/`select`)
* HTTP Basic Auth (`--password`)
* Multi-Select-Filter für Spiele und Genres
* Live-Uhr und Tag/Nacht-Umschaltung im Wheel
* GTA VI: Podcasts, Mixe, zentrale Advert/News-Pools
* `.gitignore`, `go.mod`, `requirements.txt`, `LICENSE`, `README.md`
