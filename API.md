# HTTP-API-Referenz — gta-radio

Alle Endpunkte liefern JSON. Bei aktiviertem `--password` ist HTTP Basic Auth
erforderlich.

## Packs & Kanäle

### `GET /api/packs`

Listet alle geladenen Packs.

```json
[
  { "name": "gta6_radio.radiopak", "stations": 12, "news": 1, "podcasts": 3, "playlists": 2 }
]
```

### `GET /api/channels`

Listet alle verfügbaren Kanäle (Sender, Podcasts, Playlists, Legacy).

```json
[
  { "id": "gta6_radio.radiopak#Radio Los Santos", "name": "Radio Los Santos", "logo": "/logos/...", "type": "music", "pack": "gta6_radio.radiopak", "game": "GTA VI", "genre": "Hip-Hop, Rap & R&B" }
]
```

### `GET /api/songs?q=suchbegriff`

Sucht nach Songs, Podcast-Episoden und Playlist-Tracks.

### `GET /api/channel/{id}`

Gibt Details zu einem Kanal zurück (`id` = `PackName#KanalName`).

### `GET /api/channel/{id}/next?advance=1`

Liefert das nächste Segment (Song, Ad, News, DJ, Jingle, Talk, Podcast).

## Einstellungen

### `GET /api/settings`

Gibt die aktuellen Inhaltseinstellungen zurück.

```json
{
  "contentMode": "select",
  "selectableContent": true,
  "ads": { "enabled": true, "selectable": true },
  "news": { "enabled": true, "selectable": true },
  "dj": { "enabled": true, "selectable": true },
  "talk": { "enabled": false, "selectable": true },
  "jingles": { "enabled": true, "selectable": true },
  "seek": { "enabled": true, "selectable": true },
  "ui": "wheel"
}
```

### `POST /api/settings`

Ändert einstellbare Inhalte. Body (Beispiel):

```json
{ "ads": { "enabled": false }, "news": true }
```

Nur Felder mit `selectable: true` können geändert werden.

## Independence FM

### `POST /api/independence`

Setzt den Independence-FM-Trackpool. Body:

```json
{ "tracks": [
  { "key": "track1.opus", "title": "Song", "artist": "Artist", "dur": 180, "pack": "indep.radiopak", "url": "/stream/indep.radiopak/track1.opus" }
]}
```

Antwort: `{ "count": N }`

## Streaming

### `GET /stream/{pack}/{key}`

Streamt eine Audiodatei aus einem Pack. `key` ist der JSON-Index-Schlüssel
(relativer Pfad im Pack).

### `GET /legacy-stream/{path}`

Streamt eine Legacy-Audiodatei aus `--legacy-dir`. Erfordert konfiguriertes
`--legacy-dir`.

## UI-Routen

| Route | Beschreibung |
|-------|--------------|
| `GET /` | Classic-UI oder Wheel (je nach `--ui`) |
| `GET /classic` | Classic-UI erzwingen |
| `GET /wheel` | Wheel-UI erzwingen |

## Fehler

Standard-HTTP-Statuscodes: `200` OK, `400` Bad Request, `401` Unauthorized,
`404` Not Found, `500` Internal Server Error.