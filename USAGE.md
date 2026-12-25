# Bedienungsanleitung — gta-radio Multi-GTA Webradio

## Oberflächen

`gta-radio` stellt zwei Oberflächen bereit, die über den Flag `--ui` ausgewählt
werden:

| UI | Beschreibung |
|----|--------------|
| `classic` | Liste aller Sender mit Genre/Spiel-Filtern (Standard) |
| `wheel` | GTA-Radio-Wheel: Kreisliche Senderauswahl mit Live-Uhr und Tag/Nacht-Modus |
| `select` | Umschaltung zwischen Classic und Wheel per URL-Pfad (`/classic`, `/wheel`) |

## Inhaltssteuerung

Über CLI-Flags lassen sich Inhaltsarten ein- oder ausschalten:

```powershell
.\gta-radio.exe --port 8080 --dir Pakfiles --ui wheel \
  --ads true --news false --dj select --talk false --jingles true --seek select
```

Werte: `true` (immer an), `false` (immer aus), `select` (im UI umschaltbar).
Leerer Wert fällt auf `--default` zurück.

| Flag | Bedeutung |
|------|-----------|
| `--ads` | Werbeblöcke |
| `--news` | News-Blöcke |
| `--dj` | DJ-Talk / Banter |
| `--talk` | Talk-Shows |
| `--jingles` | Jingles / Idents |
| `--seek` | Seekbar im Player |

## Inhalt-Modus (`--content`)

Steuert, welche Kanaltypen gelistet und abgespielt werden:

* `all` — alles
* `none` — nichts
* `select` / `legacy` — im UI wählbar
* `music` — nur Musiksender
* `talk` — nur Talk-Sender
* `podcast` — nur Podcasts
* `news` — nur News-Blöcke

Beispiel:

```powershell
.\gta-radio.exe --port 8080 --dir Pakfiles --content music --ui wheel
```

## Senderlogos

Logos werden lokal aus `web/logos/` geladen (nicht aus dem Internet). Die
Dateien sind `gitignored` und können mit `fetch_logos.py` ergänzt werden:

```powershell
python fetch_logos.py
```

## Unabhängigkeit FM (Independence FM)

Über `POST /api/independence` können eigene Tracks als Independence-FM-Pool
gesetzt werden. Siehe `API.md`.

## Easter Egg

Starte den Server mit `--password vicecity`, öffne `/wheel` um Mitternacht
(00:00 Uhr) im Radio-Wheel. Wenn die Live-Uhr schlägt, wechselt das Wheel kurz
in den „Vice City Neon"-Modus und spielt — falls vorhanden — den ersten Track
von `gtavi_adverts` rückwärts.

## Tipps

* Port anpassen: `--port 3000`
* Bind-Adresse ändern: `--host 127.0.0.1` (nur localhost)
* Logos fehlen? `fetch_logos.py` ausführen oder eigene PNG/SVG unter `web/logos/` ablegen.
* Packs nach Änderung neu bauen und Server neu starten.

## Low-Bandwidth-Modus (Sparmodus)

Der Sparmodus reduziert die Bandbreite durch Transcodierung auf 48k kbps Stereo (Musik/Talkshows) bzw. 24k kbps Mono (Werbung, News, Jingles, DJ-Talk, Mono-Quellen) mittels `opusdec` + `opusenc` (opus-tools). Gecachte Dateien landen unter `cache_low/`.

### Neue CLI-Flags

| Flag | Default | Bedeutung |
|------|---------|-----------|
| `--cache-dir` | `./cache_low` | Verzeichnis für den Transcoder-Cache |
| `--low-bitrate` | `48` | Bitrate für Musik & Talkshows (kbps) |
| `--low-voice-bitrate` | `24` | Bitrate für Sprache & Mono (kbps) |

### Audio-Qualität-Toggle

Neben dem `🎲 Random`-Button in beiden UIs (Classic & Wheel) befindet sich ein Ein-Klick-Toggle, der durch drei Zustände schaltet und in `localStorage` (`awc_audio_quality`) speichert:

| Zustand | Bedeutung |
|---------|-----------|
| `📶 Auto` | Automatische Downgrade bei `navigator.connection.saveData`, 2G/3G oder >2,5s Buffering |
| `📉 Low` | Erzwingt `?q=low` auf allen Stream-URLs (auch bei gutem Netz) |
| `🎧 HQ` | Erzwingt Originalqualität dauerhaft |

Im `Auto`-Modus zeigt der Button `📶 Auto (48k)` an, wenn aktiv heruntergeregelt wurde. Im aktiven Low-Modus wird `?q=low` an alle `/stream/...`-URLs angehängt (DJ-Intros/-Outros, Ads, News, Jingles, Webamp-Tracks).

### Pre-Caching

Beim Abruf von `/api/channel/{id}/next` oder `/api/track` (mit `?q=low`) liefert der Server zusätzlich ein `upcoming`-Array mit den nächsten 2 Segmenten. Diese werden serverseitig im Hintergrund (max. 2 parallele Transcodier-Jobs) in `cache_low` vortranskodiert. Der Browser lädt das nächste Segment mit `fetch({priority:'low'})` vor (maximal 1–2 voraus, Abbruch bei Senderwechsel via `AbortController`).

### Voraussetzungen

`opus-tools` (`opusenc`, `opusdec`) muss im PATH oder im aktuellen Verzeichnis verfügbar sein. Fehlen die Tools, fällt der Server lautlos auf Original-Audio zurück.