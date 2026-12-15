#!/usr/bin/env bash
# Exact acceptance fixture for the local Docker runner. No production services.
set -euo pipefail
tool="$(realpath "$1")"
image="$2"
root="$(cd -- "$(dirname -- "$0")" && pwd -P)"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
cd "$work"
git init -q --template=
printf 'module fixture.test/isolated\n\ngo 1.23\n' > go.mod
printf 'package sample\nfunc Value() int { return 1 }\n' > sample.go
printf 'not a real credential\n' > fixture-secret.txt
cat > sample_test.go <<'GO'
package sample

import (
  "net"
  "os"
  "testing"
)

func TestVerifiedInContainer(t *testing.T) {
  if Value() != 2 { t.Fatal("candidate did not fix the fixture") }
  for _, path := range []string{"/var/run/docker.sock", "/work/.git", "/work/fixture-secret.txt"} {
    if _, err := os.Lstat(path); !os.IsNotExist(err) { t.Fatalf("unexpected exposure: %s", path) }
  }
  if os.Getenv("NX_FIXTURE_PRIVATE") != "" { t.Fatal("host environment inherited") }
  if _, err := os.Create("/work/should-not-be-writable"); err == nil { t.Fatal("workspace is writable") }
  links, err := net.Interfaces()
  if err != nil { t.Fatal(err) }
  for _, link := range links { if link.Flags & net.FlagLoopback == 0 { t.Fatal("external interface available") } }
}
GO
git add .
git -c user.name=Fixture -c user.email=fixture@example.test commit -qm fixture
rev="$(git rev-parse HEAD)"
printf '{"revision":"%s","edits":[{"path":"sample.go","before":"return 1","after":"return 2"}]}\n' "$rev" > candidate.json
NX_FIXTURE_PRIVATE=outside-container bash "$root/dot-verify-go-candidate.sh" "$work" candidate.json "$tool" "$image" > verified.json
python3 - "$rev" "$image" <<'PY'
import json, sys
r = json.load(open("verified.json"))
assert r["revision"] == sys.argv[1] and r["image_id"] == sys.argv[2]
assert r["state"] == "isolated_go_test_passed" and r["tests_executed"] is True
assert r["network"] == "none" and r["publish_allowed"] is False
PY
printf '{"revision":"%s","edits":[{"path":"sample.go","before":"return 1","after":"return 3"}]}\n' "$rev" > rejected.json
if bash "$root/dot-verify-go-candidate.sh" "$work" rejected.json "$tool" "$image" > invalid-receipt.json 2> invalid-diagnostic.txt; then
  echo 'Broken candidate unexpectedly passed.' >&2; exit 1
fi
test ! -s invalid-receipt.json
grep -Fxq 'Isolated test not verified: go_test_or_build_failed (status 1). No success receipt written.' invalid-diagnostic.txt
git diff --exit-code
echo 'PASS real Docker Go candidate test and negative control; source checkout unchanged'
if [[ -n "${NX_RUNNER_EVIDENCE_OUT:-}" ]]; then cp verified.json "$NX_RUNNER_EVIDENCE_OUT"; fi
