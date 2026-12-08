# Plan

Use Git tree metadata for the path gate and Git's text matcher with name-only
output captured privately. Check a bounded commit range; on ambiguity or
tool failure, fail closed. Use the same entry point in CI and for local
verification. Keep account-wide actions, secret rotation and history
rewrites outside this feature.
