# NexusForge development rules

Read `.specify/memory/constitution.md`, the current baseline and the feature
`spec.md`, `plan.md`, `tasks.md` before editing. New features follow
`$speckit-specify`, `$speckit-plan`, `$speckit-tasks`, `$speckit-implement`
and `$speckit-converge`. Use the Go/browser gates in the README and test the
same entry points that users use. Do not equate fixture tests with live proof.

Maintain the OLED UI's contrast, visible focus, live feedback and working
portrait layouts at 390px. In the mobile workspace, distinguish a pinned
snapshot from a live container or working tree.

Use scoped read-only GitHub access. Do not add GitHub mutation endpoints or
unrestricted remote execution to the existing DOT API. Destructive changes
would require a separately approved executor with two independent confirmations,
revision-bound proposal/backup, restore proof and append-only audit. Never treat
a cleanup preview or a generated prompt as authorization.
