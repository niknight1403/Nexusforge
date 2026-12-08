# NexusForge GitHub Portfolio and DOT Development Center

## User stories
- A maintainer can inspect repositories visible to a scoped GitHub credential,
  understand the evidence and unknowns, and identify potentially overlapping
  projects without disclosing tokens, private URLs or raw source in the app.
- A maintainer can request a dry-run for selected repositories and receive
  risk-ranked proposals, revision context, before/after information and an
  audit receipt. A proposal is not an edit, archived repository or deleted branch.
- A maintainer can inspect up to three explicitly selected, authorized, pinned
  GitHub trees and derive reviewable feature ideas and Spec Kit material.
- A local operator can use an isolated computer for a bounded set of inspection
  commands with no runtime network or credentials. A snapshot in the mobile
  interface is not a terminal or a checked-out working tree.

## Acceptance and boundaries
- All new API routes require a nonempty configured app access token. No mutation
  or unauthorized repository inspection takes place in a preview.
- Missing evidence, restricted access, partial inventories, outages and
  rate limits are distinguishable from verified facts. Similarity is not proof
  of duplicate repos. A timestamp alone cannot justify archival or deletion.
- Destructive GitHub operations are excluded from this release. A future executor
  needs independent re-authorization, a revision-pinned two-step approval, a
  recoverable backup, dry-run, audit, and explicit GitHub write permissions.
- No arbitrary remote shell, unreviewed code execution, outbound agent tools,
  live GitHub resource creation, external model requests or auto-merges.
