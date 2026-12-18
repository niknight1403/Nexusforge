# WP-01 selective recovery — 2026-12-16

Base: d3c4b8fa50ab7425807d4686f9d829a08b952c76. Source PR #17 head: 220bfa9c82e38ec0b155816ceb49644e797a5745; merge base e59511186b27216a13ad31d512f3a38053365552. Existing integration branches contain only a recovery note or no unique files. Portfolio and ecosystem comparisons contain no unique file changes.

Candidate implementation 4a64b20b29b3fae017acbcb047efabac8700d53f adds all-package Go build, Go stack assertion, private output ignore checks and clean checkout assertion to existing CI. Positional CLI, graph schema, dependency evidence, server integration and browser gate remain unchanged. No wholesale WP-01 graph replacement or absolute path IDs.

PR #30 is independent: head adebd7026bd9e233280c109f40f5ffcb0d43c8b4, draft; successful workflow IDs 49712655180, 49712655374, 49712655200, 49712655205, 49712655197. No changes to that branch.

Pending: candidate PR CI on final head, including race/vet/build and browser job; review and live acceptance before merge. No production readiness, signed APK, two E2E passes or cost audit claimed. No paid resources provisioned. Sprint 13 and other loops unchanged.
