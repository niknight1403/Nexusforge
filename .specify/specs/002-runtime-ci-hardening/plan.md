# Runtime and LiteLLM CI Hardening Plan

The Go HTTP listener will be constructed through a shared server factory that applies the production request-read timeout; the same factory will allow a short timeout in a loopback regression test. The chat handler will reject trailing garbage and multiple JSON values after its single request object. Existing request-size limits, authentication, API response behavior and graceful shutdown remain intact.

The Go CI workflow will install a pinned PyYAML version, run the offline LiteLLM policy tests, and validate the Compose overlay with its local-model profile. The push path filter will include the overlay and LiteLLM configuration. The secret-hygiene workflow will apply high-confidence patterns to all tracked text files instead of excluding documentation and test/spec paths. The current system baseline and operational documentation will record runtime changes. Validation will include Go race tests, vet, build, browser logic and receipt tests, the offline LiteLLM tests, workflow/Compose YAML checks where tools exist, and the repository's secret-hygiene pattern.

Live Docker, real provider, Android-device, and deployed-service evidence will remain explicitly separate from these offline checks.
