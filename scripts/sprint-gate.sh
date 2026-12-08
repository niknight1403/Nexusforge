#!/usr/bin/env bash
# Verify one clean development checkpoint; never publish or deploy.
set -euo pipefail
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
require_clean
printf 'PASS local_checkpoint=%s scope=go-race-vet-build-browser-logic\n' "$start"
