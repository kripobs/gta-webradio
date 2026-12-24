# Installation — gta-radio Multi-GTA Webradio

Diese Anleitung beschreibt die Installation und den ersten Start von `gta-radio`.

## Voraussetzungen

| Komponente | Mindestversion | Zweck |
|------------|----------------|-------|
| Go | ≥ 1.21 | Server kompilieren und ausführen |
| Python | ≥ 3.10 | Build-Skripte für `.radiopak` / `.newspak` |
| `curl_cffi` | ≥ 0.7.0 | `enrich_artists.py`, `fetch_logos.py` |

### Go installieren

1. [Go herunterladen](https://go.dev/dl/) und installieren.
2. Prüfen: `go version`

### Python installieren

1. [Python herunterladen](https://www.python.org/downloads/) und installieren.
2. `curl_cffi` installieren:
   ```powershell
   pip install curl_cffi
   ```

## Repository klonen / einrichten

```powershell
git clone https://github.com/<user>/gta-radio.git
cd GTA6RadioGo
```

## Packs bauen (erforderlich vor dem Start)

Der Server benötigt gebaute Packs unter `Pakfiles/` (oder einem anderen
`--dir`).

```powershell
# GTA VI
python build_gta6_packs.py --src ./export_gta6 --out Pakfiles

# GTA V
python build_gtav_packs.py --src ./export_gtav --out Pakfiles

# GTA IV
python build_gta4_packs.py --src ./export_gta4 --out Pakfiles
```

Die Skripte verpacken ausschließlich `.opus`-Dateien im `AWCPACK1`-Format.
`.wav`-Dateien werden ignoriert.

Detaillierte Quell-Layouts, eine Audio-Konvertierungsanleitung (FFmpeg) sowie
ein rechtlicher Hinweis zu Audio-Quellen finden Sie in [`BUILD.md`](BUILD.md).

## Server kompilieren

```powershell
go build -ldflags="-s -w" -o gta-radio.exe .
```

## Ersten Start

```powershell
.\gta-radio.exe --port 8080 --dir Pakfiles --ui wheel
```

Dann im Browser öffnen:

```
http://localhost:8080
```

### Mit Passwort (HTTP Basic Auth)

```powershell
.\gta-radio.exe --port 8080 --dir Pakfiles --ui wheel --password deinPasswort
```

Beim ersten Request wird ein Benutzername/Passwort abgefragt. Das Passwort ist
der Wert von `--password`, der Benutzername wird nicht geprüft.

### Mit Legacy-Radio-Dateien (GTA 1–IV)

```powershell
.\gta-radio.exe --port 8080 --dir Pakfiles --legacy-dir ./legacy_radio --ui classic
```

## Pakfiles sauber halten (git)

Die Dateien `*.exe`, `*.opus`, `*.radiopak`, `*.newspak`, `*.pak`, `*.wav`,
`Pakfiles/`, `packs/` und `web/logos/` sind in `.gitignore` ausgeschlossen und
sollen nicht ins Repository committet werden.

## Nächste Schritte

Siehe `USAGE.md` für die Bedienung und `API.md` für die HTTP-API.