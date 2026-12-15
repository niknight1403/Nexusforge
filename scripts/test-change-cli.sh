#!/usr/bin/env bash
# Execute only the synthetic Go fixture created by this script.
set -euo pipefail
binary="$(realpath "$1")"
scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
export GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off
mkdir "$scratch/source"
cd "$scratch/source"
git init -q --template=
printf 'module fixture.test/change\n\ngo 1.23\n' > go.mod
printf 'package sample\n\nfunc Value() int { return 1 }\n' > sample.go
printf 'package sample\nimport "testing"\nfunc TestValue(t *testing.T) { if Value()!=2 { t.Fatal("wrong value") } }\n' > sample_test.go
git add .
git -c user.name=Fixture -c user.email=fixture@example.test commit -qm fixture
head="$(git rev-parse HEAD)"
printf '{"revision":"%s","edits":[{"path":"sample.go","before":"return 1","after":"return 2"}]}\n' "$head" |
  "$binary" -checkout "$PWD" > "$scratch/receipt.json"
python3 - "$scratch" "$head" <<'PY'
import hashlib, json, pathlib, sys
root = pathlib.Path(sys.argv[1])
r = json.loads((root / "receipt.json").read_text())
assert r["revision"] == sys.argv[2] and r["changed_paths"] == ["sample.go"]
assert r["state"] == "candidate_unverified" and r["tests_executed"] is False
encoded = r["patch"].encode()
assert hashlib.sha256(encoded).hexdigest() == r["patch_sha256"]
(root / "candidate.patch").write_bytes(encoded)
PY
test -z "$(git status --porcelain)"
git clone -q --local "$PWD" "$scratch/candidate"
cd "$scratch/candidate"
git apply "$scratch/candidate.patch"
go test ./...
grep -Fq 'return 1' "$scratch/source/sample.go"
grep -Fq 'return 2' sample.go
echo 'PASS exact source commit, candidate application, Go test and untouched original checkout'
