# WP-01 recovery: authenticated multi-repository graph export

Goal: restore direct CLI remote portfolio scanning from #17 without replacing
the existing local Graph contract or the remote single-repository API.

- Use the existing read-only authenticated inventory and revision-pinned scanner.
- Require explicit repeated repository names or a single owner, maximum 200.
- Reject mixed local and remote inputs and inaccessible selections.
- Preserve per-repository partial coverage and configuration omission counts.
- Separate remote JSON format and ignored private default file. Use the existing
  atomic 0600 writer. Failed scans must leave an earlier output intact.
- No execution of repository code, remote writes, secret export, or paid services.

Implementation and verification tasks:
1. Add selection and batch export using the existing ecosystem Client.
2. Expose CLI flags; retain the local positional interface and output schema.
3. Add HTTP-contract regression tests for visibility, ordering, partial
   coverage, credential redaction, mode 0600, and failure preservation.
4. Require Go race/vet/build, browser, secret hygiene, Docker and Android CI.
5. Separately verify live GitHub access with a scoped credential before
   claiming live portfolio acceptance.
