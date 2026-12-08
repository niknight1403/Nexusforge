# NexusForge GitHub and DOT implementation plan

- HTTP/JSON in the existing Go server and embedded mobile-first web application.
  Android remains a WebView client with no GitHub or LLM credentials.
- `/api/dot/portfolio`: bounded, read-only discovery and evidence for the
  selected page. Reuse scoped GitHub authentication and HTTP test fixtures.
- `/api/dot/cleanup/plan`: validate requested repository identities against
  accessible inventory, then produce hard-classified dry-run proposals.
  Persist a digest-addressed private receipt; no write endpoint.
- `/api/dot/workspace`: up to three authorized Git tree snapshots pinned to
  commits; derive evidence-backed review suggestions and Spec Kit documents.
- Operator computer: a separate Docker image and local script, no daemon socket
  mounted in NexusForge. Mount only explicitly selected checkouts, read-only.
  No shell input or arbitrary scripts, no network, limited resources.
- Gate: tests for rejected access, input bounds, dry-run durability and
  immutable receipts, then race/vet/build, browser, upstream proxy contract,
  Compose validation and credential scan. Container-runtime and GitHub-linked
  production checks remain separate evidence.
