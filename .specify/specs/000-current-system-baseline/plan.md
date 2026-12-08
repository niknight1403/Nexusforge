# Current System Baseline: Architecture and Verification

## Components and data flow

1. Browser or Android WebView requests the Go app at `/`. The access token is
   held in browser session storage and sent as `X-NexusForge-Token`.
2. `cmd/nexusforge` owns the listener and drains requests on shutdown.
   `internal/server` owns API responses, provider dispatch and the embedded UI.
3. `GET /api/providers` exposes configured provider status; `POST /api/chat`
   calls the allowed provider chain. Local Ollama is separate from opt-in
   remote Groq, OpenRouter, Gemini and HTTPS Ollama. A provider returning a
   configuration entry is not live evidence.
4. `GET /api/ecosystem/repositories` discovers authorized GitHub repositories;
   `GET /api/ecosystem/scan` collects revision-bound manifest evidence;
   `GET /api/ecosystem/candidates` derives integration proposals.
5. `POST /api/ecosystem/roadmap` validates the request against the expected
   revision and stores an accepted task. The read-only counterpart lists saved
   tasks; exact-key retries are resolved from storage before upstream lookups.
6. `internal/ecosystem` coordinates persisted JSON via filesystem locking,
   atomic writes and sync operations under `NEXUSFORGE_ECOSYSTEM_DIR`.
   No database, package registry or distributed queue is required by the app.
7. Docker builds the Go binary and runs it as an unprivileged user. Compose maps
   the state volume and publishes the local host port only on loopback.
   Android build and lint use Gradle; Node and Python serve test tooling only.

## Contracts and dependencies

- Public health: `GET /healthz`. Providers, chat, discovery, scan, candidates
  and roadmap operations require the access token when configured. The token
  is mandatory for non-loopback binds; tokenless loopback is supported. Repo inspection needs
  `NEXUSFORGE_GITHUB_TOKEN` provided at runtime with scoped read access.
- Browser regression suite runs local Go with Playwright/Chromium. GitHub,
  provider calls and hosted persistence are separate external dependencies.
- Verify with `scripts/sprint-gate.sh --browser` and the tracked-source
  secret-hygiene workflow; exact CI recipes are under `.github/workflows/`.
  For live acceptance, use the separate workflow and an authorized isolated
  project; see `docs/development/operations.md`.

## WP-01 audit export

`cmd/nexus-scan` exports a versioned, local-only graph from pinned Git snapshots.
The established authenticated GitHub portfolio and HTTP contracts are unchanged.

## WP-02: GitHub-Graph

Der geschützte bestehende Scan unterstützt ein optionales Graph-Format.
Cache-Key: GitHub-Repo-ID, Name, Commit, Tree und Parser-Version.

## WP-03: Capability-Review

Der Hub ruft das Graph-Format pro ausgewähltem Repository auf und filtert
nur erfolgreich geladene oder ausdrücklich fehlgeschlagene Befunde der
aktuellen Sitzung. Match übernimmt einen Hinweis, führt aber nichts aus.

## WP-04: Zuständigkeiten und Commit-Hygiene

Siehe den [Schnittstellenvertrag](../../../docs/development/repository-contracts.md)
für Repo-Grenzen, lokalen Scanner, Ausnahmen und CI-Prüfumfang.

## WP-05: Vergleich von Capability-Befunden

Der Hub vergleicht zwei ausgewählte Sitzungssnapshots mit gleicher Parser-Version.
Die Gruppen sind Beobachtungen, keine Kompatibilitätsprüfung; beide Revisionen
und Grenzen des Scans stehen direkt beim Vergleich.
