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
* Logos fehlen? `fetch_logos.py` ausführen oder eigene PNG/SVG unter
  `web/logos/` ablegen.
* Packs nach Änderung neu bauen und Server neu starten.