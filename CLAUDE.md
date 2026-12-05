# CLAUDE.md – WP-Plattform

Die Spezifikation steht in **PROJEKT.md** und ist die verbindliche Grundlage. Den UI-Entwurf findest du in `docs/entwurf.html`.

## Arbeitsweise
- Antworten auf Deutsch, kurz und präzise.
- Bei Änderungen nur die geänderten Dateien zeigen bzw. nennen, keine unveränderten Dateien wiederholen.
- Arbeite in der Reihenfolge der Meilensteine aus PROJEKT.md, Abschnitt 10. Pro Meilenstein ein Commit (oder eine kleine Commit-Serie).
- Weicht etwas von PROJEKT.md ab, kurz begründen und PROJEKT.md im selben Commit anpassen.
- Annahmen ausdrücklich als „Annahme:“ markieren.

## Technik
- Go ≥ 1.26, Modulname `github.com/meckpomboy/wp-plattform`. Kein CGO (`modernc.org/sqlite`).
- Nur die Abhängigkeiten aus PROJEKT.md, Abschnitt 2. Weitere nur mit Begründung.
- UI-Texte auf Deutsch, Code-Bezeichner und Kommentare auf Englisch.
- `html/template` immer mit Auto-Escaping, kein `template.HTML` für Nutzereingaben.
- Templates und Assets per `embed`. Kein Node, kein CDN.

## Sicherheitsregeln (nicht verhandelbar)
- Externe Befehle nur über `exec.CommandContext(ctx, name, args...)` mit Timeout, **nie** über `sh -c` mit zusammengesetzten Strings.
- Jede Eingabe validieren, bevor sie in Befehle, Pfade oder die Caddy-Konfiguration gelangt (Domain, Slug, Paket-Slug, Version, Dateinamen). Das gilt auch für Werte aus Uploads (Header, ZIP-Inhalt).
- Secrets nie loggen, nie in Job-Logs, Fehlermeldungen oder Kommandozeilen-Argumenten. MariaDB: `-e MYSQL_PWD` ohne Wert, der Wert nur in `cmd.Env`. Sonst Übergabe per stdin oder temporärer `--env-file` (0600).
- `docker exec` in Site-Container immer mit `-u www-data`; Container-Ausgaben und Volume-Inhalte sind nicht vertrauenswürdig.
- Secrets in SQLite nur verschlüsselt speichern (`internal/crypto`).
- Jede POST-Route des Panels braucht eine Session und ein CSRF-Token. Neue Routen sind standardmäßig geschützt (Allowlist nur für `/login`, den 2FA-Schritt und statische Assets). Der getrennte Adminer-Origin hat eine eigene Absicherung (PROJEKT.md 7.11).
- Panel, Adminer, Adminer-Proxy und Site-Ports nur auf 127.0.0.1 binden. Caddy-Admin nur über Unix-Socket.
- Adminer nie unter dem Origin des Panels ausliefern (nur `db.<admin-domain>`).
- ZIP-Uploads auf Path-Traversal und Symlinks prüfen, Größen begrenzen, nie auf dem Host entpacken.
- `WPP_DEV=1` schaltet nie Authentifizierung oder CSRF ab und bindet nur an 127.0.0.1.

## Befehle
- Bauen: `go build ./cmd/wpp`
- Tests: `go test ./...`
- Prüfen: `go vet ./...` und `gofmt -l .` (beides muss leer bzw. fehlerfrei sein)
- Lokal starten (ohne Docker-Funktionen): `WPP_DEV=1 go run ./cmd/wpp serve`

## Tests
- Docker, WP-CLI und restic laufen über Interfaces, damit Tests einen Fake-Runner nutzen können.
- Ende-zu-Ende-Tests nur auf einem Test-VPS, nie auf Produktion. Let's Encrypt dabei mit dem Staging-Endpunkt.
