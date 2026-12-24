# Sicherheitspolitik — gta-radio

## Unterstützte Versionen

Nur der neueste `main`-Branch wird aktiv gepflegt. Ältere Branches erhalten
keine Sicherheitsupdates.

## Schwachstellen melden

Sicherheitslücken bitte nicht öffentlich in Issues posten. Stattdessen:

1. Issue erstellen mit dem Label `security`
2. Oder den Projektbetreuer direkt kontaktieren
3. Betroffene Komponente und Version angeben
4. Schritte zur Reproduktion beschreiben

## Bekannte Sicherheitshinweise

* **HTTP Basic Auth** (`--password`) überträgt das Passwort Base64-kodiert.
  Immer über HTTPS einsetzen, wenn das Radio im Netzwerk erreichbar sein soll.
* Der Server bindet standardmäßig an `0.0.0.0` (alle Interfaces). Für lokalen
  Betrieb `--host 127.0.0.1` verwenden.
* `stream`-Endpunkte erlauben Pfad-Zugriffe auf Pack-Interna. Path-Traversal
  wird über `filepath.Clean` und `..`-Prüfungen abgewehrt.
* `legacy-stream` prüft ebenfalls auf `..` im Pfad.

## GTA-Material

Diese Software enthält keine urheberrechtlich geschützten GTA-Inhalte. Die
Nutzung von GTA-Musik, Logos und Marken obliegt dem Nutzer und den
Rechteinhabern (Rockstar Games / Take-Two Interactive).