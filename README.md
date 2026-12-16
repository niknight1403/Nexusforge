# NexusForge

Go chat backend, mobile web UI, Android HTTPS WebView client, and selectable free-tier/local LLM routing.

## Run locally

Requires Go 1.23+. For local inference set `OLLAMA_BASE_URL` and run:

```sh
export NEXUSFORGE_ACCESS_TOKEN="choose-a-long-unique-random-secret"
go run ./cmd/nexusforge
```

Open http://127.0.0.1:8080 from the same machine. For local Ollama set `OLLAMA_BASE_URL=http://127.0.0.1:11434`, start Ollama and pull a model such as `ollama pull llama3.2`. Remote LLM routes are disabled by default, even when API keys are present, because free-tier availability does not guarantee zero cost. Only after approving potential charges, set `NEXUSFORGE_ALLOW_REMOTE_LLM=true` and configure the relevant `GROQ_API_KEY`, `OPENROUTER_API_KEY`, `GEMINI_API_KEY` or HTTPS `OLLAMA_BASE_URL`. Enabled providers are tried in order: Groq, OpenRouter, Gemini, Ollama. Model overrides: `GROQ_MODEL`, `OPENROUTER_MODEL`, `GEMINI_MODEL`, `OLLAMA_MODEL`. Remote HTTP Ollama URLs are rejected. Monitor provider billing and quotas separately; this switch does not enforce a spending limit.

## Docker deployment

```sh
cp .env.example .env
# Edit .env: set a strong random NEXUSFORGE_ACCESS_TOKEN and at least one provider
docker compose up --build -d
curl -f http://127.0.0.1:8080/healthz
```

Compose binds only to loopback on the host. To connect a phone remotely, configure a real HTTPS reverse proxy, authentication, firewall, and domain. The Go server rejects non-loopback binds unless an access token is set. Docker does not automatically provide hosting or Ollama access from a host loopback address.

## API and Android

`GET /healthz` is public; `GET /api/providers` and `POST /api/chat` require the `X-NexusForge-Token` header when a token is set. The browser UI keeps the token in sessionStorage. It does not persist chats on the server. Use HTTPS whenever outside the local machine.

The Android app connects to an existing HTTPS server and contains neither the backend nor provider API keys. Its debug APK is built by GitHub Actions workflow **Android debug APK**; retrieve the artifact from a successful run. A production-signed APK and live model test need separate deployment validation.

## Quality checks

See [Betrieb & Abnahme](docs/development/operations.md) for the offline browser gate, storage requirements and the separate live acceptance.

```sh
go test -race ./...
go vet ./...
go build ./cmd/nexusforge
docker build -t nexusforge:local .
```

CI runs Go tests, vet, compilation, image build, Compose config validation and a separate Android debug APK build. The software is a single-user chat foundation, not yet an autonomous multi-agent product.

## Spec-Driven Development Workflow

The active coding-agent integration is Codex (nine project skills in
`.agents/skills/`). Install the pinned upstream CLI in user space:

```sh
uv tool install 'specify-cli @ git+https://github.com/github/spec-kit.git@4ffb98d96e958f51492544e31a6edeee2f029cfd'
specify version
specify check
```

Project bootstrap, scripts and templates are already tracked. Do not run
`specify init --force` over this checkout. Before starting a feature, read
[the constitution](.specify/memory/constitution.md) and the existing system
[spec](.specify/specs/000-current-system-baseline/spec.md),
[plan](.specify/specs/000-current-system-baseline/plan.md) and
[tasks](.specify/specs/000-current-system-baseline/tasks.md). Open Codex in the
repository and enter these **in the agent chat**, one at a time:

```text
$speckit-specify
$speckit-plan
$speckit-tasks
$speckit-implement
$speckit-converge
```

Supply the requested behavior and acceptance cases with `$speckit-specify`.
New feature folders default to `specs/`; the existing-system baseline above is
a separately maintained reference.
Review the generated spec, plan and tasks before implementation. Check the
constitution and update the baseline when behavior changes. Do not commit the
active local feature pointer `.specify/feature.json`, generated agent state
or credentials. Spec Kit does not change runtime dependencies or deploy the app.

## Optional: internes LiteLLM-Gateway

Compose-Overlay `compose.litellm.yaml` setzt den Text-Chat auf den internen
OpenAI-kompatiblen Proxy (`http://litellm:4000/v1`). Kein Host-Port für
LiteLLM oder Ollama. Ohne Overlay oder `LITELLM_BASE_URL` bleibt der bisherige
direkte Router verfügbar. Wenn das Gateway konfiguriert ist, gibt es bei
Fehlern **keinen** direkten Provider-Bypass. Das LiteLLM-Image (1.112.3)
ist per Digest fixiert. Der Startgenerator liest `config/litellm/config.yaml`
und schreibt nur aktive Routen und Secret-Referenzen in eine private temporäre
Konfiguration.

| Alias | Reihenfolge mit freigegebenen und konfigurierten Cloud-Routen |
|---|---|
| `fast-free` (Standard) | OpenRouter → Groq → Gemini → lokales Ollama |
| `coder-default` | Groq → OpenRouter → Gemini → lokales Ollama |
| `reasoning-default` | Gemini → OpenRouter → Groq → lokales Ollama |
| `local-fallback` | Nur Ollama |

Ohne `NEXUSFORGE_ALLOW_REMOTE_LLM=true` verwenden alle Aliase ausschließlich
Ollama. Cloud-Provider ohne eigenen Key werden auch im freigegebenen Modus
übersprungen. **Auch `fast-free` ist bei Cloud-Freigabe keine Kostengarantie.**
LiteLLM darf bei 429/Fehlern bis zu drei andere Routen versuchen. Konfiguriert
sind 60 Sekunden Cooldown, sechs Sekunden je Cloud-Aufruf, 22 Sekunden für
Ollama und null Wiederholungen derselben Route pro Anfrage. Ein lokaler
Modellname oder ein Alias ist kein Nachweis für JSON-/Tool-Fähigkeiten.

1. `.env.example` nach `.env` kopieren, wenn die Datei noch nicht existiert.
   `LITELLM_MASTER_KEY` getrennt vom `NEXUSFORGE_ACCESS_TOKEN` setzen
   (z. B. einen frischen Wert aus `openssl rand -hex 32`). Beide Werte im
   Secret Store oder in der ungetrackten `.env` halten.
2. Für den kostenlosen lokalen Betrieb `OLLAMA_BASE_URL=http://ollama:11434`
   und `OLLAMA_MODEL=llama3.2` setzen. Das optionale Modellprofil benötigt
   lokalen Arbeitsspeicher, Plattenplatz und einmaligen Modelldownload.
3. Bestehende Keys `GROQ_API_KEY`, `OPENROUTER_API_KEY` und `GEMINI_API_KEY`
   nur im ausdrücklich freigegebenen Cloud-Modus setzen. Modelle optional per
   `GROQ_MODEL`, `OPENROUTER_MODEL`, `GEMINI_MODEL` überschreiben. Den
   Standardalias mit `LITELLM_MODEL_ALIAS` wählen. Wenn der Proxy separat läuft,
   muss `LITELLM_BASE_URL` auf dessen `/v1` zeigen.

```sh
docker compose -f compose.yaml -f compose.litellm.yaml --profile local-model config --quiet
docker compose -f compose.yaml -f compose.litellm.yaml --profile local-model up -d --build
docker compose -f compose.yaml -f compose.litellm.yaml --profile local-model exec ollama ollama pull llama3.2
docker compose -f compose.yaml -f compose.litellm.yaml ps
curl -fsS http://127.0.0.1:8080/healthz
```

Der Container-Healthcheck prüft intern `/health/liveliness`, nicht die
Modellverfügbarkeit. Danach im bestehenden NexusForge-Chat eine kurze echte
Testnachricht senden. Konfigurationen nach einer Änderung mit demselben
`up -d`-Befehl und zusätzlich `--force-recreate` für `litellm nexusforge`
neu einlesen. Nur die CLI-Liveness und ein synthetischer Upstream-Test gelten
nicht als Produktiv- oder Modellnachweis.

Für SDKs: Base-URL `http://127.0.0.1:8080/api/llm`, API-Schlüssel
`NEXUSFORGE_ACCESS_TOKEN` (nie der LiteLLM-Master-Key). Der geschützte
`POST /api/llm/chat/completions` reicht Text, `response_format`,
Function-Tool-Schemas und SSE an LiteLLM durch, soweit das jeweilige Modell
sie unterstützt. Er führt keine Tools aus und akzeptiert keine
Routing-Overrides oder Multimedia-URLs. `/api/chat` bleibt textkompatibel.
Vom SDK angebotene Modellverwaltung wird über diese App-Route nicht exponiert.

Reproduzierbarer Proxy-Vertragstest mit echtem LiteLLM und lokalen HTTP-Fixtures
(keine realen Anbieteraufrufe und kein Modellguthaben):

```sh
uv run --no-project --with 'litellm[proxy]==1.112.3' python scripts/test-litellm.py --live litellm
scripts/sprint-gate.sh --browser
```

## Portfolio und DOT-Entwicklungsbereich

Öffne **Portfolio & DOT** im Projekt-Hub. Der Server benötigt einen eigenen
`NEXUSFORGE_ACCESS_TOKEN` und einen lesenden `NEXUSFORGE_GITHUB_TOKEN`
(alternativ `GITHUB_TOKEN`). Das Portfolio ist auf die mit diesem Token
sichtbaren Repositories begrenzt. Kategorien, Überschneidungen und mögliche
Pflegearbeiten sind Hinweise mit getrenntem Status für fehlende Evidenz.
Die detailreiche Analyse ist paginiert; nicht sichtbare Repositories werden
nicht als leer oder inaktiv behandelt.

**Cleanup** erstellt nur eine Vorschau. Die App ändert weder Topics noch
Branches, archiviert oder löscht nichts und ändert keine Sichtbarkeit. Jeder
erfolgreiche Dry-Run erhält einen privaten, mit SHA-256 adressierten Beleg
unter `DOT_AUDIT_DIR/dot-cleanup-audit` (Standard: unter
`NEXUSFORGE_ECOSYSTEM_DIR`). Die Datei enthält den Entwurf und vorhandene
Vorher-/Rückrollinformationen, aber keine GitHub-Aktionsfreigabe. Der Digest
erkennt eine nachträgliche Änderung einer vorliegenden Datei, ersetzt jedoch
kein externes, manipulationssicheres Backup. Nutze ein dauerhaftes, privates
Volume und sichere die Belege bei Bedarf getrennt.

**DOT** liest die Dateibäume von bis zu drei ausgewählten Repositories an
konkreten Commits und schlägt überprüfbare Verbesserungen, Integrationen
oder Projektideen vor. Die kopierbaren Spec-Kit-Entwürfe sind keine
implementierten Features. Es gibt keinen Browser-Terminalzugriff, keine
automatische GitHub-Repo-Erstellung und keine Ausführung fremder Projektdateien.

**Lokaler Computer, getrennt vom Server:** Mit lokalem Docker und einem Kernel
mit rekursiv schreibgeschützten Bind-Mounts (Linux 5.12+) lassen sich bis zu drei
bereits vorhandene eigene Checkouts inspizieren. Kein Docker-Socket im Server,
kein Netzwerk während der Inspektion, keine Credentials, kein Schreibzugriff auf
die Checkouts. Das Terminal zeigt nur feste Status-, Dateibaum- oder
Diff-Statistik-Ausgaben; es führt kein Projekt und keine beliebigen Befehle aus.

```sh
docker build -f config/dot/Dockerfile -t nexusforge-dot-inspector:local .
scripts/dot-computer.sh status /pfad/zum/checkout
scripts/dot-computer.sh files /pfad/zum/checkout
scripts/dot-computer.sh diff /pfad/zum/checkout
```

### Planung: Mobile IDE mit Termux

### Lokaler, freiwilliger Go-Replay

Der Replay prüft genau den aufgezeichneten Qwen-Vorschlag für das
NexusForge-Portfolio-Paket am angegebenen sauberen Git-Commit. Er erzeugt
keine neue Modellantwort und ändert den Checkout nicht. Nutze das Skript
und das `nexus-change`-Binary aus einer vertrauenswürdigen NexusForge-Revision.
Voraussetzung ist ein bereits vorhandenes, lokal vorbereitetes Go-Image mit
unveränderlicher ID. Der Test lädt kein Image und hat keinen Netzwerkzugriff.

```sh
bash scripts/dot-replay-portfolio.sh --run-local-portfolio-replay \
  /pfad/zum/checkout <voller-commit> /pfad/zu/nexus-change \
  sha256:<lokale-image-id> /pfad/ausserhalb/des/checkouts/pruefbeleg.json
```

Alternativ kannst du im NexusForge-DOT-Snapshot **Lokalen Prüfauftrag speichern** wählen und den Commit-Parameter oben durch `--request /pfad/zum/nexusforge-pruefauftrag.json` ersetzen. Die Datei enthält ausschließlich Projekt, Commit und die fest vorgegebene Replay-Operation; sie führt nichts aus. Der lokale Aufruf bleibt ausdrücklich erforderlich.

Für die Vorlagenprüfung kann die ausdrücklich freigegebene lokale
Auftragsdatei stattdessen `operation: "portfolio-template-replay"` verwenden.
Die Datei bleibt an dasselbe NexusForge-Repository und den exakten Commit
gebunden. Sie wählt nur zwischen zwei fest hinterlegten Modellvorschlägen;
zusätzliche Anweisungen oder Befehle werden abgewiesen. Im mobilen DOT-Snapshot kannst du beide Aufträge explizit auswählen.
Ein Beleg einer anderen Auftragsart wird auch bei korrektem SHA-256 abgewiesen.


**Neue Modellantwort für die Vorlagenprüfung:** Das optionale Werkzeug
`scripts/dot-record-template-proposal.py --record-template` nimmt denselben
Vorlagen-Prüfauftrag, einen exakten lokalen Checkout, das offizielle CPU-Archiv
`llama-b13304-bin-ubuntu-x64.tar.gz` und die dazu festgelegte
Qwen2.5-Coder-0.5B Q4_K_M GGUF entgegen. Gib diese Dateien über `--checkout`,
`--request`, `--runtime-archive` und `--model` an. `--new-proposal` erwartet
einen neuen JSON-Pfad außerhalb des Checkouts. Es gibt keinen Modell-API-Aufruf
und keinen automatischen Download. Die Ausgabe ist ausdrücklich ein
**ungeprüfter Vorschlag**; sie ändert keine Dateien im Repo, führt keinen Patch
aus und wird nicht als erfolgreicher Prüfbeleg akzeptiert. Der bestehende
Replay nutzt weiterhin seine separat aufgezeichnete Modellantwort.

Für denselben festen Replay gibt es auf einem Linux-Desktop mit Python/Tk
ein lokales Start-/Stopp-Fenster. Es öffnet keinen Server und führt nichts
aus, bis du auf **Offline-Test starten** klickst:

```bash
python3 scripts/dot-replay-desktop.py \
  --checkout /pfad/zum/nexusforge-checkout \
  --request /pfad/zum/nexusforge-pruefauftrag.json \
  --trusted-binary /pfad/zum/nexus-change \
  --local-go-image sha256:<lokale-image-id> \
  --new-receipt /pfad/ausserhalb-des-checkouts/ergebnis.json
```

Die Voraussetzungen und Schutzgrenzen sind dieselben wie bei der CLI.
**Stoppen** (oder das Fenster schließen) wartet auf das Ende des zuständigen
lokalen Prozesses. Nach Erfolg zeigt das Fenster die SHA-256-Prüfsumme des
geschriebenen Belegs. Das Fenster läuft weder im gehosteten DOT noch in der
Android-App.


Der Beleg wird nur nach beiden Tests geschrieben: Die Regression muss
ohne Änderung scheitern und mit dem Vorschlag bestehen. Das Skript
überschreibt keine Dateien. Ein laufender lokaler Replay kann mit Strg+C abgebrochen werden; dabei wird der Docker-Test beendet und kein Erfolgsbeleg geschrieben. Für die lokale Browserprüfung in **Portfolio
& DOT** müssen Projekt und Snapshot-Commit übereinstimmen. Verwende die
ausgegebene SHA-256 aus deiner vertrauenswürdigen Laufumgebung.
Die UI startet den Runner nicht und es wird nichts veröffentlicht.

Der [Masterprompt für NexusForge Mobile IDE](docs/development/NexusForge-Termux-DOT-Masterprompt.md) beschreibt den geplanten DOT-Chat, den lokalen Job-Runner und die Android-/Termux-Abnahme. Die Termux-Anbindung und das manuelle PTY sind damit noch nicht implementiert.

### Optional: exklusiver Free Route Hunter

Bei gesetztem `FREE_ROUTE_HUNTER_BASE_URL` oder `FREE_ROUTE_HUNTER_API_KEY`
ist der Hunter die einzige mögliche Chatroute. Beide Werte sind erforderlich.
Unvollständige oder ausgefallene Hunter-Konfigurationen nutzen weder LiteLLM
noch direkte Provider als Ersatz; die strukturierte LiteLLM-Route bleibt dann
deaktiviert. Das Dashboard ruft nur den Katalogstatus ab und kennzeichnet ihn
als Metadaten, nicht als Live-Modellnachweis. Ein Hunter-Chat muss eine
Free-Only-Antwort mit bestätigter kostenloser Route liefern.

### WP-01: Privaten Repository-Graph exportieren

```sh
go run ./cmd/nexus-scan -out data/nexus-graph.json \
  niknight1403/Nexusforge=. niknight1403/Vision=/pfad/zum/vision-checkout
```

Der Befehl nimmt vorhandene Git-Checkouts oder Bare-Snapshots (auch aus GitHub)
und liest den getrackten Stand von `HEAD`, nicht die Arbeitsdateien. Er führt
keinen Fetch, keine projektspezifischen Skripte und keine LLM-Aufrufe aus.
Hinweise zu Python, Gradle und Actions sind **Dateiindikatoren**, keine Auswertung
der Konfiguration. Abhängigkeitsbelege stammen aus dem strukturiert gelesenen
Root-`package.json`; Versionen, freie Texte und sensible Dateiinhalte werden
nicht exportiert. Hygiene markiert verdächtige Dateien, nicht tatsächlich
enthaltene Secrets. Der private Graph ist byte-stabil bei gleichem Git-Stand
und gleicher Eingabe. Bei fehlerhafter Eingabe oder ungültigem Root-Manifest
endet der Befehl mit Exit 1 und ersetzt keinen bestehenden Graph.

### WP-02: GitHub-Evidenz im vorhandenen Scan

`GET /api/ecosystem/scan?repository=owner%2Frepository&format=graph` liefert
den GitHub-Graph für ein Repository im sichtbaren Inventar. Verwende den
bestehenden Header `X-NexusForge-Token`; der GitHub-Lesetoken verbleibt am
Server. Ohne `format=graph` bleibt die bisherige Antwort unverändert.

Der Graph basiert auf dem aktuell aufgelösten Commit. Bei gleichem Commit
und gleicher Parser-Version entfallen mit konfiguriertem
`NEXUSFORGE_ECOSYSTEM_DIR` weitere Baum- und Blobabrufe. Die Revision und
Sichtbarkeit werden trotzdem live geprüft. Ein Ausfall liefert keinen alten
Graph als frisches Ergebnis. Die Antwort enthält `revision` im Objekt
`repo` und `cacheHit`. Fehler: `422 invalid-manifest` für ungültiges
Root-`package.json`, `429` bei GitHub-Limits (numerisches `Retry-After`,
wenn verfügbar), `502/504 unavailable` bei unvollständiger Evidenz.
Repos außerhalb des Inventars bleiben `404`.

Die feste Auswahl erkennt PEP-621-/Poetry-/Pytest-Abschnitte, literale
Android-Gradle-Plugins und bestimmte GitHub-Actions-Setup-Schritte. Die
Erkennung ist bewusst zeilenbasiert und führt weder Gradle noch Workflows
aus. Sie validiert nicht die gesamte Konfigurationssprache und lässt
dynamische Includes unberücksichtigt. Maximal zwölf zusätzliche
Konfigurationsblobs bis je 256 KiB; `partial` signalisiert ausgelassene
Dateien. Secrets und Rohtexte erscheinen nicht in der Antwort.

### WP-03: Capability-Befunde im Projekt-Hub

Synchronisiere die Projekte und öffne **Capability-Befunde** auf einer
Projektkarte. Der Hub vergleicht bereits abgefragte Projekte nach Stack,
Evidenzstatus und Hygiene. Jeder Befund nennt den Git-Commit, Cache-Status,
Datei- und Abhängigkeitssignale sowie die Zahl ausgelassener Konfigurationen.
**Match prüfen** übernimmt bei einem unterstützten Abhängigkeitshinweis
lediglich Quelle und Bedarf. Zielwahl und Analyse bleiben manuell.

Bei vorübergehendem Fehler kann der bisherige Befund als *Vorheriger Stand*
sichtbar bleiben. Ein nicht mehr sichtbares Repository verliert seine
alten Belege, ein Wechsel des Zugriffstokens leert alle Capability-Befunde.
Die gefilterte Übersicht ist sitzungslokal; ungeprüfte Projekte sind nicht in
den Trefferzahlen enthalten. Android zeigt diese Oberfläche über den
bestehenden HTTPS-WebView; dafür wurde kein separates APK veröffentlicht.

### WP-04: Repository-Grenzen und Git-Hygiene

Der [Schnittstellenvertrag](docs/development/repository-contracts.md) trennt
NexusForge-Katalog und Roadmap von Modellrouting und Agentenausführung.
`python3 scripts/check-git-hygiene.py` prüft den committeten Stand.
Mit `--base origin/main` werden auch die neuen Commits einzeln geprüft.
Die Ausgabe enthält keine Trefferzeilen, Dateinamen oder Secret-Werte.

### WP-05: Zwei Capability-Befunde vergleichen

Unter **Projekt-Hub → Capability-Befunde → Befunde vergleichen** zwei
bereits geladene Projekte wählen. Die Übersicht trennt gemeinsam beobachtete
Stack-, Fähigkeits-, Konfigurations- und Abhängigkeitshinweise von einseitig
beobachteten Hinweisen und nennt beide Commits. Teilweise geprüfte Befunde
bleiben gekennzeichnet. Ältere Befunde nach einem fehlgeschlagenen neuen
Scan, nicht sichtbare Repos und unterschiedliche Parser-Versionen werden
nicht als gültiges Paar verglichen.

Der Vergleich verwendet nur die Sitzung im Browser: keine zusätzliche
GitHub-Abfrage, Schreibaktion, Kompatibilitätszusage oder automatische
Integration.

### WP-06: Vergleich lokal herunterladen

Wähle im Projekt-Hub zwei gültige Befunde und klicke **Vergleich als JSON
herunterladen** im Browser. Die Datei enthält nur dieses Projektpaar, die
beiden Commit-IDs, Prüfversion und Abdeckung sowie die nach Gruppen sortierten
bekannten Hinweise. Unbekannte Hinweise werden gezählt, aber nicht exportiert.
Die Datei kann private Projektnamen enthalten; es findet kein Upload statt.
Ein Export ist kein Kompatibilitäts- oder Integrationsnachweis.

### WP-07: Grenzen der Prüfung erkennen

Der Vergleich trennt ausgelassene Konfigurationen nach Scan-Limit, Dateigröße
und nicht unterstützter Zeichenkodierung. Konfigurationen ohne UTF-8 zählen
zum Abfragebudget, auch wenn sie keine Signale liefern. Bei einem teilweise
geprüften Gegenprojekt markiert die Übersicht einseitige Befunde als dort
nicht sicher auszuschließen. Alte Berichte ohne Aufschlüsselung zeigen
„Gründe nicht verfügbar“. JSON 1.1.0 ergänzt je Projekt `configOmissions`
mit Zählern oder `null` für Altberichte. Die API liefert die Zähler additiv.
Dieser Scan prüft weder die gesamte Codebasis noch laufende Systeme.

### WP-01: Mehrere GitHub-Repositories direkt exportieren

Mit einem lesenden, auf die gewünschten Repositories begrenzten
`NEXUSFORGE_GITHUB_TOKEN` (alternativ `GITHUB_TOKEN`) in der Umgebung:

```sh
go run ./cmd/nexus-scan -repo owner/repo-a -repo owner/repo-b
go run ./cmd/nexus-scan -owner owner
```

Der direkte Export nutzt dasselbe autorisierte Inventar und denselben
revisionsgebundenen GitHub-Graph wie der Hub. Er ist auf 200 ausgewählte
Repositories und standardmäßig 20 Minuten begrenzt. `-timeout` und `-out`
können angepasst werden. Owner- und einzelne Repo-Auswahl sind alternativ;
lokale Checkouts werden weiterhin über den ursprünglichen Befehl exportiert.
Der neue private Standardpfad ist `data/nexus-github-graph.json`. Das Format
`nexusforge-github-graph` enthält die einzelnen vorhandenen Graph-Befunde samt
Teilabdeckung und einer Zusammenfassung. Es ersetzt nicht das lokale
Graph-Schema. Fehler oder fehlende Sichtbarkeit ersetzen keine vorhandene
Ausgabedatei. Teilabdeckung bleibt ausdrücklich sichtbar. Keine Zugangsdaten,
Remote-Schreibaktionen, LLM-Aufrufe oder Laufzeit-Funktionsnachweise.

Der Graph erkennt außerdem die festen LiteLLM-Konfigurationspfade als statischen
Routing-Hinweis sowie bekannte OpenAI-/OpenRouter-Abhängigkeiten. Pfadindikatoren
sind keine Abhängigkeitsbelege und beweisen keine funktionierende Modellroute.
Die Parser-Version 3 invalidiert frühere GitHub-Graph-Caches.
