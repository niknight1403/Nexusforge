#!/usr/bin/env bash
# Authorized NexusForge source only: never apply a candidate to this checkout.
set -euo pipefail
(( $# == 4 )) || exit 2
source_dir="$(realpath "$1")"
expected="$2"
tool="$(realpath "$3")"
image="$4"
root="$(cd -- "$(dirname -- "$0")" && pwd -P)"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
[[ "$expected" =~ ^[a-f0-9]{40}$ ]]
test "$(git -C "$source_dir" rev-parse HEAD)" = "$expected"
test -z "$(git -C "$source_dir" status --porcelain --untracked-files=no)"
python3 - "$source_dir" "$expected" "$work" "$root/fixtures/local-qwen-nexus-portfolio-response.txt" <<'PY'
import hashlib, json, pathlib, re, sys
checkout, revision, work = pathlib.Path(sys.argv[1]), sys.argv[2], pathlib.Path(sys.argv[3])
assert (checkout / "go.mod").read_text().splitlines()[0] == "module github.com/niknight1403/Nexusforge"
source, tests = ("internal/portfolio/classification.go", "internal/portfolio/classification_test.go")
before = (checkout / source).read_text()
assert before.count('import "fmt"') == before.count('repo.FullName==""') == 1
raw = pathlib.Path(sys.argv[4]).read_bytes()
assert hashlib.sha256(raw).hexdigest() == "2bd3928304505b5fa27a3ddb189d1b2aac3998932c8a240590d3703440430339", "response does not match the recorded local inference"
match = re.fullmatch(rb'(strings\.[A-Z][a-zA-Z]*\(repo\.FullName\)=="") \[end of text\]\n{1,3}', raw)
assert match is not None, "unsafe or out-of-scope proposal format"
proposed = match[1].decode("ascii")
after = before.replace('import "fmt"', 'import ("fmt"; "strings")').replace('repo.FullName==""', proposed)
before_test = 'if _,err:=Classify(Repository{},nil);err==nil{t.Fatal("missing identity accepted")}'
assert (checkout / tests).read_text().count(before_test) == 1
test_edit = {"path": tests, "before": before_test, "after": before_test + '\n if _,err:=Classify(Repository{FullName:"  \\t  "},nil);err==nil{t.Fatal("blank identity accepted")}'}
(work / "baseline.json").write_text(json.dumps({"revision":revision,"edits":[test_edit]}))
(work / "candidate.json").write_text(json.dumps({"revision":revision,"edits":[{"path":source,"before":before,"after":after},test_edit]}))
PY
if bash "$root/dot-verify-go-candidate.sh" "$source_dir" "$work/baseline.json" "$tool" "$image" portfolio > "$work/baseline-result.json" 2> "$work/baseline-diagnostic"; then
  echo "Regression must fail without the candidate." >&2
  exit 1
fi
test ! -s "$work/baseline-result.json"
grep -Fxq 'Isolated test not verified: go_test_or_build_failed (status 1). No success receipt written.' "$work/baseline-diagnostic"
bash "$root/dot-verify-go-candidate.sh" "$source_dir" "$work/candidate.json" "$tool" "$image" portfolio > "$work/result.json"
test -z "$(git -C "$source_dir" status --porcelain --untracked-files=no)"
python3 - "$work/result.json" "$expected" "$NX_RUNNER_REAL_EVIDENCE_OUT" <<'PY'
import json, pathlib, sys
r = json.loads(pathlib.Path(sys.argv[1]).read_text())
assert r["revision"] == sys.argv[2] and r["tested_package"] == "./internal/portfolio"
assert set(r["changed_paths"]) == {"internal/portfolio/classification.go","internal/portfolio/classification_test.go"}
assert r["tests_executed"] is True and r["publish_allowed"] is False and r["network"] == "none"
r.update({"source_repository": "niknight1403/Nexusforge", "source_scope": "actual_project_checkout",
          "baseline_nonzero": True, "source_checkout_unchanged": True, "edit_origin": "recorded_local_model_response",
          "model": "Qwen2.5-Coder-0.5B-Instruct-GGUF", "inference_runtime": "llama.cpp b13304 CPU",
          "response_sha256": "2bd3928304505b5fa27a3ddb189d1b2aac3998932c8a240590d3703440430339", "live_inference_in_ci": False})
pathlib.Path(sys.argv[3]).write_text(json.dumps(r,sort_keys=True)+"\n")
PY
