# NexusForge Constitution

## I. Keep the current architecture explicit

Go 1.23 and the standard library own the HTTP/JSON API and serve the embedded HTML,
CSS and JavaScript from `internal/server/`. The Android client is Java 17 and
Gradle (SDK 35, min 26), with an HTTPS WebView. Repository inventory, manifest
evidence and roadmap persistence belong in `internal/ecosystem/`; portfolio
operations and reports belong in `internal/portfolio/` and `cmd/portfolio-audit/`.
Roadmap state uses files on one durable Linux volume, not SQL. Preserve existing
API/status contracts and document migrations before changing persisted formats.

## II. Protect data, credentials and budgets

Use HTTPS for remote traffic and require the access token for non-loopback binds.
GitHub inventory uses a scoped read token; a roadmap entry must not write to a
remote repository or dispatch work. Never embed credentials in URLs, Git, logs,
build artifacts, browser bundles or feature specs. Commit only the root
`.env.example` with dummy values, never runtime `.env` variants or agent state.
Remote LLMs remain off by default. Configuration is not proof of provider access,
free quota or a successful answer. Keep production, live testing and paid actions
separately authorized.

## III. Require reproducible verification

On a clean feature commit run `scripts/sprint-gate.sh --browser`: Go race tests
and compilation/type checking, vet, JS regressions, Python receipt tests and a
real localhost Chromium run. Run the same tracked-source secret-hygiene gate
used in CI, plus scan the actual feature diff (including documentation). When
changing image, Android or persistence behavior, also require the corresponding
Docker/Compose, Android `assembleDebug lintDebug`, and Docker volume gates.
Report any required gate that could not run as unverified, never as passed.
Keep real provider, physical Android and deployed durability evidence separate.

## IV. Define completion before implementation

Start from an explicit feature specification, plan and testable tasks. Keep
the system baseline consistent with changes to existing behavior. Verify both
success and failure at the user entry point; no placeholder response, fake
success, dead action or mock in a production path. Test doubles are allowed only
in tests and must be identified separately from live evidence.

## V. Preserve explicit control over DOT and portfolio actions

Maintain high-contrast OLED mobile UI with visible focus and accurate
pending/error/evidence states. DOT snapshot reads never execute code.
GitHub metadata proposals do not make changes; to introduce destructive actions,
require a tested backup/restore, dry-run and two independent approvals bound
to the exact proposed changes and repository revisions.

## Governance

The constitution is versioned. Amend it in a reviewed commit with the reason,
affected gates and migration path. Bump major for altered guarantees, minor
for new rules and patch for clarifications.

**Version**: 1.1.0 | **Ratified**: 2026-12-08 | **Last Amended**: 2026-12-08
