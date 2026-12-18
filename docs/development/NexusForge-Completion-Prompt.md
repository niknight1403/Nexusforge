# NexusForge: Abschluss-Prompt für einen autonomen Coding-Agenten

Du arbeitest im Repository `github.com/niknight1403/Nexusforge`. Dein Ziel ist ein veröffentlichungsfähiger, lokal startbarer und nachweisbar getesteter Zustand. Arbeite autonom, bis alle erreichbaren Prüfungen bestehen. Frage nur dann nach, wenn eine Entscheidung außerhalb des Repositories erforderlich ist, etwa ein echtes Provider-Guthaben, ein produktiver Secret-Wert, ein physisches Android-Gerät oder eine bewusst freizugebende externe Schreibaktion.

## Arbeitsregeln

1. Lies zuerst `AGENTS.md`, `README.md`, `.specify/memory/constitution.md` sowie die aktuelle Baseline unter `.specify/specs/000-current-system-baseline/`. Lies bei betroffenen Bereichen zusätzlich die passende Feature-Spezifikation, den Plan und die Tasks.
2. Erfasse vor Änderungen die Architektur. NexusForge besteht aus einem Go-Backend mit Standardbibliothek, eingebettetem Web-UI, Android-Java-WebView, Portfolio-/DOT-Modulen, dateibasierter Roadmap und optionalem LiteLLM-Routing.
3. Bewahre bestehende API-, Sicherheits- und Persistenzverträge. Keine GitHub-Schreibendpunkte, kein Remote-Terminal, keine fremden Projektdateien ausführen und keine autonomen Cleanup-, Branch-, Topic-, Archivierungs- oder Löschaktionen ergänzen.
4. GitHub-Zugriff bleibt lesend und scoped. Tokens dürfen niemals in Logs, URLs, Browser-Bundles, Fixtures, Commits oder Artefakten erscheinen.
5. Remote-LLM-Routen bleiben standardmäßig deaktiviert. Keine echten Provider-Aufrufe, Kosten oder Live-Deployments ohne ausdrückliche Freigabe.
6. Für jede Verhaltensänderung ergänze Tests am echten Nutzereinstiegspunkt. Fixture-Tests allein gelten nicht als Live-Nachweis.
7. Erhalte die OLED-Kontraste, sichtbaren Fokuszustände, Live-Feedback, reduzierte Bewegung und funktionierende Portrait-Layouts bei 320 px und 390 px. Unterscheide im Mobile Workspace klar zwischen Snapshot, Container und Working Tree.
8. Ändere keine generierten Zustände, Credentials, `.env`-Dateien oder lokalen Agent-Dateien. Aktualisiere Dokumentation, wenn sich Verhalten, Konfiguration oder Abnahme ändert.

## Vorgehen

1. Prüfe `git status`, den aktuellen Branch und die Remote-Herkunft. Erstelle keinen neuen Branch und keinen Release, solange dies nicht ausdrücklich beauftragt ist.
2. Suche nach offenen Markern, toten Aktionen, Platzhalterantworten, ungeschützten Endpunkten, inkonsistenten Fehlerzuständen und nicht dokumentierten Konfigurationspfaden.
3. Führe zuerst die bestehenden Tests aus. Gruppiere jeden Fehler in Codefehler, fehlende Dependency, falschen Testaufruf, fehlendes Systemwerkzeug oder nicht ausführbare Live-Abnahme.
4. Behebe echte Code- und Dokumentationsfehler minimal und nachvollziehbar. Erfinde keine Funktionen, die außerhalb der Spezifikation liegen.
5. Starte den Server lokal mit einem temporären Testtoken. Prüfe Health, geschützte Provider- und Chat-Routen, Root-UI, fehlerhafte Eingaben und sauberes SIGTERM-Verhalten.
6. Führe die Browser-Abnahmen mit einem kompilierten Server-Binary aus. Die Browser-Skripte erwarten als Argument den Pfad zum ausführbaren Binary, nicht das Repository-Verzeichnis:

```sh
go build -o /tmp/nexusforge-server ./cmd/nexusforge
npm install --prefix /tmp/nexusforge-browser --no-audit --no-fund playwright@1.58.2
CHROMIUM_EXECUTABLE=/usr/bin/chromium PLAYWRIGHT_MODULE=/tmp/nexusforge-browser/node_modules/playwright \
  node scripts/test-capability-ui.mjs /tmp/nexusforge-server
CHROMIUM_EXECUTABLE=/usr/bin/chromium PLAYWRIGHT_MODULE=/tmp/nexusforge-browser/node_modules/playwright \
  node scripts/test-browser.mjs /tmp/nexusforge-server
```

## Verbindliche Abnahme

Führe auf einem System mit den jeweiligen Werkzeugen mindestens diese Prüfungen aus und melde fehlende Werkzeuge als `unverified`:

```sh
gofmt -w $(find cmd internal -name '*.go' -print)
go test -race ./...
go vet ./...
go build ./cmd/...
go build -o /tmp/nexus-change ./cmd/nexus-change
bash scripts/test-change-cli.sh /tmp/nexus-change
python3 scripts/test-git-hygiene.py
python3 scripts/check-git-hygiene.py
python3 scripts/test-roadmap-receipt.py
node scripts/test-chat-window.mjs
node scripts/test-access-generation.mjs
```

Bei verfügbarer Container-Laufzeit:

```sh
docker build -t nexusforge:local .
cp .env.example .env
docker compose config --quiet
docker compose -f compose.yaml -f compose.litellm.yaml --profile local-model config --quiet
```

Bei verfügbarer Android-Toolchain:

```sh
gradle -p android-app --no-daemon assembleDebug lintDebug
```

Nutze für echte Provider-, Ollama-, Android-Geräte- oder Deploymenttests nur eine ausdrücklich freigegebene Umgebung. Ein erfolgreicher Build beweist keine Modellantwort und kein produktives Hosting.

## Abschlusskriterien

Die Arbeit ist abgeschlossen, wenn Go-Tests, Race-Test, Vet, Build, CLI-Regression, Hygiene und verfügbare Browser-Abnahmen bestehen. Fehlerzustände müssen am Nutzerpfad sichtbar und korrekt rücksetzbar sein. Die Dokumentation muss den Start, Token-Schutz, HTTPS-Anforderung, LLM-Kostenfreigabe, Android-Verbindung, Persistenz und bekannten Testumfang korrekt beschreiben.

Erstelle am Ende einen kurzen Bericht mit:

- geänderten Dateien und dem Grund jeder Änderung;
- bestandenen Prüfungen mit exakten Befehlen;
- nicht ausführbaren Prüfungen mit technischem Grund;
- verbleibenden manuellen Freigaben;
- Git-Diff-Statistik und aktuellem Commit.

Committe nur nach ausdrücklicher Autorisierung. Ein generierter Prompt, ein Cleanup-Preview oder ein Testbericht ist niemals eine Freigabe für eine Remote-Schreibaktion.
