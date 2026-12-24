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
* `--out` — Zielverzeichnis (Default `Pakfiles`)
* `--game` — Spiel-Name im JSON-Index (Default `GTA VI`)

### Quell-Layout

```
<sender>/                         -> Musik- oder Talk-Sender
    <song>/track.opus
    INTRO/*.opus
    GENERAL/*.opus
    TO/*.opus
    ID_*/*.opus                    -> Jingles
    SOLO_*/*.opus                  -> Voices
    TIME/*.opus                    -> Voices
<podcast>/                        -> Podcast
    episodes/*.opus
<playlist>/                       -> Mix / Playlist
    tracks/*.opus
ADVERTS/*.opus                    -> zentrale Werbung (gta6_adverts.radiopak)
NEWS/*.opus                       -> zentrale News (gta6_news.newspak)
```

Nur `*.opus` wird verpackt; `*.wav` wird ignoriert.

## `build_gtav_packs.py` — GTA V

```powershell
python build_gtav_packs.py --src ./export_gtav --out Pakfiles
```

Baut GTA-V-Packs aus `./export_gtav`, inkl. zentralem `gtav_adverts.radiopak`
und `gtav_news.newspak`.

## `build_gta4_packs.py` — GTA IV

```powershell
python build_gta4_packs.py --src ./export_gta4 --out Pakfiles
```

Baut GTA-IV-Packs aus `./export_gta4`. Logos liegen lokal unter
`web/logos/gta4/` und werden von `radio.go` zugeordnet.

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