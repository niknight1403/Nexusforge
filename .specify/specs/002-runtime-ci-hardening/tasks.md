# Runtime and LiteLLM CI Hardening Tasks

- [x] Define bounded HTTP request reading and offline gateway CI acceptance criteria.
- [x] Apply a production request-read timeout and add a stalled-body regression test.
- [x] Reject trailing garbage and concatenated JSON values in the authenticated chat endpoint.
- [x] Add LiteLLM policy tests and overlay validation to CI.
- [x] Remove broad Markdown/test/spec exclusions from tracked-text secret scanning.
- [x] Update the observed system baseline and operational evidence table.
- [x] Run available local gates, including the now-passing Chromium test; record Docker/Android runtime and live-provider checks as unverified where tools are unavailable.
