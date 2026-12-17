# Betrieb & Abnahme

## Zwei getrennte Betriebsprofile

- **Lokale Prüfung:** an `127.0.0.1` binden, ein separates Test-Datenverzeichnis und einen nur für den Test erzeugten Zugriffstoken verwenden. Keine Provider- oder GitHub-Zugangsdaten aus der Arbeitsumgebung übernehmen.
- **Abnahme eines Dienstes:** eigenes Testprojekt, eigener Token aus dem Secret Store, ein privates und dauerhaftes Datenverzeichnis (`NEXUSFORGE_ECOSYSTEM_DIR`) und gültiges HTTPS. Den Dienst nicht parallel mit unabhängigem Speicher skalieren: Das Roadmap-Schloss koordiniert ausschließlich Prozesse auf demselben lokalen Volume mit funktionierenden Dateisperren. Ein kurzlebiges Dateisystem ist kein dauerhafter Speicher. Bei SIGTERM schließt der Prozess den Listener und lässt laufende Anfragen bis zu acht Sekunden fertig werden. Plane eine längere Stop-Frist des Hosts ein; ein erzwungener Abbruch ist kein Nachweis für eine sauber abgeschlossene Anfrage.

Bei Docker Compose wird der Dienst im Container auf `0.0.0.0` gebunden, der veröffentlichte Port auf dem Host aber nur auf `127.0.0.1`. Für Mobilgeräte einen HTTPS-Reverse-Proxy benutzen, nicht den Container-Port öffentlich freigeben. `NEXUSFORGE_ACCESS_TOKEN` ist bei einem nicht lokalen Bind zwingend. Niemals Token in URLs, Git, Logs oder Bildschirmaufnahmen aufnehmen. Eine rotierte Zugangsinformation muss im Browser neu eingegeben werden; der Browser behält sie nur in der Sitzung.

Der HTTP-Server begrenzt die gesamte Lesezeit eines Requests auf 30 Sekunden
(einschließlich Body). Die vorhandenen Größenbegrenzungen für Request-Bodies
bleiben zusätzlich aktiv. Ein Proxy sollte Requests seinerseits zeitlich
begrenzen und diese serverseitige Obergrenze nicht unnötig verlängern.

## Prüfgates und Aussagekraft

| Nachweis | Was damit belegt ist |
|---|---|
| `scripts/sprint-gate.sh` | Go-Race-Tests, Vet, Build, JS-Regressionen und HTTP-Receipt-Tests auf einem sauberen Commit. Die JS- und Receipt-Tests laufen ebenfalls im Go-CI-Workflow, ohne Live-Geheimnisse oder externe Zugriffe. |
| Go CI LiteLLM-Prüfung | Offline-Routen-/Kostenrichtlinien-Tests und Compose-Overlay-Validierung belegen Konfigurationsregressionen, nicht erreichbare Anbieter oder echte Modellantworten. |
| Isolierter Chromium-Test | Bedienung eines lokalen, echten NexusForge-Prozesses im Browser. Kein Android-Gerät und keine echte Modellantwort. |
| `GET /healthz` | Der Prozess antwortet. Das beweist weder GitHub-Zugriff noch funktionierende Modelle oder dauerhaften Speicher. |
| `GET /api/providers` | Die Optionen sind konfiguriert (`configuration_only`), nicht live verifiziert. Remote-Modelle bleiben ohne Kostenfreigabe deaktiviert. |
| Workflow **Live roadmap acceptance** | Mit eigens freigegebenen Quell-/Zielrepos und lesendem `NEXUSFORGE_GITHUB_TOKEN`: echtes Manifest, Task, Idempotenz und Persistenz über Containerersatz. Kein Beleg für das Hosting-Volume eines anderen Dienstes. |
| Abnahme des Zielservers | HTTPS, fehlender/falscher Token abgewiesen, gültiger Token akzeptiert, Testeintrag nach Dienstneustart unverändert und auf dem Mobilgerät überprüft. Getrennt nachweisen. |

## Wenn etwas rot ist

- **Start scheitert mit `NEXUSFORGE_ACCESS_TOKEN is mandatory for non-loopback binding`:** Zunächst den Secret-Namen in der Dienstkonfiguration prüfen; den Wert nicht auslesen oder ausgeben. Nicht auf öffentliche Bindung ohne Authentifizierung ausweichen.
- **Nach Neustart fehlt eine Aufgabe:** Erst den konfigurierten Datenpfad und den Volume-Mount prüfen. Kein leeres Volume als Ersatz anhängen und keine Aufgabe neu erzeugen, um die Prüfung zu bestehen.
- **`roadmap_capacity` (HTTP 409):** Das Volume enthält bereits 1.000 verschiedene Aufgaben. Derselbe Auftrag kann unverändert erneut abgerufen werden; keine automatische Löschung. Eine Archivierung oder Migration separat planen.
- **Keine Modelle bestätigt:** Konfiguration und Netz-/Providerstatus getrennt prüfen. Kein automatischer Wechsel auf kostenpflichtige Routen. Vor einer Bereitstellung Hosting-Kosten und verfügbares Kontingent prüfen; eine vorhandene Instanz ist kein Nachweis für eine kostenfreie Bereitstellung samt dauerhaftem Volume.

## Lokalen Browser-Nachweis wiederholen

Mit lokal installiertem Go 1.23+, Node (mit `fetch`), Python 3, Playwright und Chromium:

```sh
export PLAYWRIGHT_MODULE=/absoluter/pfad/zu/playwright
export CHROMIUM_EXECUTABLE=/absoluter/pfad/zu/chromium
scripts/sprint-gate.sh --browser
```

Ohne Overrides lädt das Skript das lokal auflösbare Modul `playwright` und benutzt dessen bereits installierten Standardbrowser. Es lädt keine Werkzeuge nach. Nur `browser=pass` bescheinigt den angeforderten Browser-Lauf. Der Test verwendet einen temporären Datensatz, einen frischen Sitzungstoken und ausschließlich Loopback; er sendet keine Chatnachricht und ruft weder GitHub noch einen Modellanbieter auf.

## Lokaler Änderungskandidat

`go run ./cmd/nexus-change -checkout /pfad/zum/eigenen/checkout < edits.json`
erzeugt einen prüfbaren Patch, ohne den Original-Checkout zu verändern.
`edits.json` enthält den vollständigen Git-Hash als `revision` und zwischen
einem und vier konkreten Textersetzungen in `edits` (jeweils `path`,
`before`, `after`). Beispiel:

```json
{
  "revision": "0123456789abcdef0123456789abcdef01234567",
  "edits": [{"path":"main.go","before":"return 1","after":"return 2"}]
}
```

Der Befehl liest getrackte Bytes des angegebenen Commits, keine
uncommitteten Arbeitsdateien. Er akzeptiert nur kleine, reguläre
Quell-/Textdateien; doppelte Treffer, Symlinks, geschützte Pfade und
veraltete Revisionen werden abgelehnt. Er führt keine Tests, Hooks,
Installationen, LLM- oder GitHub-Aktionen aus. Der JSON-Beleg enthält
`candidate_unverified`, den Patch und dessen SHA-256. Der Patch kann
Quelltext enthalten und bleibt privat. Vor einer Übernahme muss der Patch
separat geprüft und in einer freigegebenen isolierten Umgebung getestet
werden. Diese CLI ist kein freigeschalteter autonomer Server-Runner.

### Isoliertes Testprofil für einen Go-Änderungskandidaten

Das getrennte Kommando `bash scripts/dot-verify-go-candidate.sh CHECKOUT EDITS_JSON NEXUS_CHANGE_BINARY LOCAL_GO_IMAGE_ID`
akzeptiert ausschließlich eine lokal vorbereitete unveränderliche Image-ID,
ein ausdrücklich ausgewähltes Checkout und eine konkrete Änderung ohne
Netzwerkzugriff. Es testet nur kompakte Go-Projekte ohne Fremdmodule und
nicht-Go-Testdaten. Der Runner lädt nichts selbst nach. Die CI baut ihr
Scratch-Image aus der dort installierten Go-Toolchain. Nur bei bestandenem
Container-Test entsteht ein Beleg; er erlaubt keine Veröffentlichung.
Kein Browser-Terminal, Modellaufruf oder automatisches Plugin-Setup.

### Modellnachweis am echten NexusForge-Checkout

Der schmale Portfolio-Test nimmt eine tatsächlich lokal auf CPU erzeugte und
per SHA-256 gebundene Qwen-Antwort für eine einzelne Go-Bedingung entgegen.
Der Compiler und die Regressionstests laufen im bestehenden Netzwerk-losen
Docker-Profil; die Negativkontrolle läuft ohne Modelländerung. Das Modell
läuft nicht in CI. Der Test verändert weder Checkout noch Remote-Branch und
erteilt keine Freigabe. Andere Projektarten und frei konfigurierbare Befehle
sind nicht Bestandteil dieses Nachweises.
