# WP-01 – Capability graph

Status: implementation in progress. Extend the existing Go 1.23 ecosystem package; no new runtime service or JavaScript backend.

## Specification
- Input: explicit GitHub repository slugs (read-only scoped token) and/or local Git working-tree roots. With no explicit repositories discover authorized owner repositories, optionally filtered by owner.
- Resolve immutable commit; inspect the tracked tree and bounded regular manifest blobs. Never execute repository code or read .env contents. Locally inspect unignored environment paths without reading contents.
- Record stack, entrypoints, dependencies, capability evidence, hygiene and parse warnings. Evidence is not runtime verification. Incomplete trees and unreadable manifests fail closed; malformed manifests are reported, not silently interpreted as valid.
- Versioned JSON schema 1.0.0, sorted stable ordering, timestamped scan, atomic private output data/nexus-graph.json, exit 1 on hard errors. Hygiene failures are represented in successful scan results, not hidden.
- No remote writes, LLM calls, paid infrastructure, cleanup or deployment.

## Plan / tasks
1. Add graph types, deterministic evidence extraction and hygiene.
2. Implement local Git and revision-pinned GitHub sources via existing client.
3. Add CLI and private atomic writer; document runtime env and schema.
4. Test fixture Git repos (including tracked/unignored env), parser and validation, remote HTTP contract using test-only transport. Run Go race tests, vet, build, browser and secret gates; live remote access separately.
5. Keep existing API and roadmap contracts unchanged. No merge before CI evidence.

## Acceptance
Real local Git fixture scan, malformed manifest warning, absent manifest fallback, incomplete remote tree rejected, no credentials in output, failed scan leaves previous output untouched. Graph stable for identical inputs and injected timestamp. Production GitHub token not available to CI unless separately authorized.
