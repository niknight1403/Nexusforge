# Runtime and LiteLLM CI Hardening

## User stories
- As an operator, I need incomplete HTTP request bodies to have a bounded read duration so authenticated slow clients cannot hold server connections indefinitely.
- As a maintainer, I need the optional LiteLLM configuration compiler, cost-policy fixtures and Compose overlay to be exercised in CI so regressions are caught before merge.

## Acceptance criteria
- The production HTTP server applies a 30-second overall request-read timeout while retaining the existing 10-second header and 60-second idle timeouts.
- A focused regression test sends a partial authenticated request body and verifies that the server terminates it within a short deterministic test deadline.
- The chat API accepts exactly one complete JSON request and returns HTTP 400 for trailing garbage or a second JSON value.
- CI runs `scripts/test-litellm.py` against its local policy fixtures without contacting model providers or spending credits.
- CI validates the base Compose configuration and the LiteLLM overlay, including the `local-model` profile.
- The credential-pattern workflow scans tracked text files, including documentation, tests and specifications, without broad path exclusions.
- Existing API contracts and the default remote-model opt-in policy remain unchanged.

## Out of scope
- Live provider acceptance, external network-based model tests, deployment, production credentials, Android behavior changes, and GitHub workflow action pinning.
