# Beitragsrichtlinien — gta-radio

Wir freuen uns über Beiträge! So kannst du mitwirken:

## Issues melden

* Fehlerbeschreibung und erwartetes Verhalten angeben
* GTA-Spiel und Pack-Name nennen (falls relevant)
* Screenshots oder Logs beifügen

## Pull Requests

1. Repository forken
2. Feature-Branch erstellen: `git checkout -b feature/mein-feature`
3. Änderungen vornehmen
4. Code prüfen:
   ```powershell
   go build ./...
   go vet ./...
   ```
5. Commit erstellen mit aussagekräftiger Nachricht
6. Push und Pull Request öffnen

## Code-Stil

* Go: `gofmt` konform, Kommentare auf Deutsch oder Englisch
* Python: PEP 8, Docstrings bei Funktionen
* HTML/JS: Einrückung mit 2 Leerzeichen, keine externen Abhängigkeiten neu hinzufügen ohne Absprache

## Was nicht committet werden darf

Siehe `.gitignore`:
* `*.exe`, `*.opus`, `*.radiopak`, `*.newspak`, `*.pak`, `*.wav`
* `Pakfiles/`, `packs/`, `web/logos/`
* `__pycache__/`, `*.pyc`

## Lizenz

Mit einem Beitrag erklärst du dich mit der MIT-Lizenz (`LICENSE`) einverstanden.

## Verhalten

Respektvoller Umgang erwartet. Diskriminierung, Belästigung oder Spam werden
nicht toleriert.