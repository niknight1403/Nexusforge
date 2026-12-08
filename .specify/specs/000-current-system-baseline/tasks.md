# Current System Baseline: Prioritized Follow-ups

Items marked complete are backed by the local sprint checks, not deployed acceptance.

- [x] **P1 / NX-04:** Make unconfirmed roadmap saves recoverable in the browser.
  Offer only an explicit retry of the same accepted input; prove the payload
  is identical, and invalidate pending retries on session changes.
- [ ] **P1 / NX-04, NX-05:** Accept the deployed roadmap only with scoped test
  repos, verified HTTPS and a durable volume. Test wrong/valid token,
  revision check, idempotency and unchanged receipt after service replacement.
- [x] **P2 / NX-05:** Validate the full UI roadmap response before replacing a
  previous valid list; add regressions for a partially malformed response.
- [ ] **P2 / NX-06:** Exercise the debug APK on a physical Android device.
  Verify connection, failure feedback, rotation and token entry. Keep this
  separate from Gradle lint and Chromium results.
- [ ] **P2 / NX-02:** Perform a real local Ollama response check when an authorized
  local instance is available; distinguish unavailable, misconfigured and
  model-ready states without enabling remote providers.
- [ ] **P3 / NX-04, NX-05:** Specify an opt-in archival policy before raising the
  1,000-item limit. Protect receipts and verify restore against a test volume.
