#!/usr/bin/env bash
# Verify one clean development checkpoint; never publish or deploy.
set -euo pipefail
browser=not-requested
if (( $# > 0 )); then
  if [[ $# != 1 || "$1" != --browser ]]; then
    printf '%s\n' 'Usage: scripts/sprint-gate.sh [--browser]' >&2
    exit 2
  fi
  browser=requested
fi
export GOTOOLCHAIN=local GOPROXY=off
root="$(git -C "$(dirname "$0")" rev-parse --show-toplevel)"
cd "$root"
start="$(git rev-parse HEAD)"
require_clean() {
  test -z "$(git status --porcelain --untracked-files=normal)" || {
    printf '%s\n' 'Checkpoint blocked: working tree has uncommitted changes.' >&2
    exit 1
  }
  test "$(git rev-parse HEAD)" = "$start" || {
    printf '%s\n' 'Checkpoint blocked: HEAD changed during checks.' >&2
    exit 1
  }
}
require_clean
scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
git diff-tree --check HEAD^ HEAD
go test -race -count=1 ./...
go vet ./...
go build -o "$scratch/nexusforge" ./cmd/nexusforge
test -x "$scratch/nexusforge"
node scripts/test-chat-window.mjs
node scripts/test-access-generation.mjs
python3 scripts/test-roadmap-receipt.py
python3 scripts/check-sprint-ledger.py --self-test
python3 scripts/test-git-hygiene.py
python3 scripts/check-git-hygiene.py --base HEAD^
if [[ "$browser" == requested ]]; then
  node scripts/test-browser.mjs "$scratch/nexusforge"
  node scripts/test-dot-ui.mjs
  node scripts/test-capability-ui.mjs "$scratch/nexusforge"
  browser=pass
fi
require_clean
printf 'PASS local_checkpoint=%s scope=go-race-vet-build-browser-logic-receipt browser=%s\n' "$start" "$browser"
