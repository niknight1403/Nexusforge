#!/usr/bin/env bash
# Explicit opt-in for one recorded patch in the NexusForge portfolio package.
set -euo pipefail
if (( $# != 6 && $# != 7 )) || [[ "$1" != --run-local-portfolio-replay ]]; then
  echo 'Usage: dot-replay-portfolio.sh --run-local-portfolio-replay CHECKOUT COMMIT_OR_--request_FILE TRUSTED_NEXUS_CHANGE_BINARY LOCAL_GO_IMAGE_ID NEW_RECEIPT_JSON' >&2
  exit 2
fi
shift
source_dir="$(cd -- "$1" && pwd -P)"
shift
if [[ "$1" == --request && $# == 5 ]]; then
  expected="$(python3 - "$2" <<'PY_REQUEST'
import json, os, re, stat, sys
def unique(pairs):
    result = {}
    for key, value in pairs:
        if key in result:
            raise ValueError("duplicate key")
        result[key] = value
    return result
try:
    with os.fdopen(os.open(sys.argv[1], os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as f:
        if not stat.S_ISREG(os.fstat(f.fileno()).st_mode):
            raise ValueError("not a regular file")
        data = f.read(4097)
    if not 0 < len(data) <= 4096:
        raise ValueError("invalid length")
    req = json.loads(data.decode("utf-8"), object_pairs_hook=unique)
    if not isinstance(req, dict) or set(req) != {"schema", "operation", "source_repository", "revision"}:
        raise ValueError("unexpected schema fields")
    if (req["schema"] != "nexusforge-local-replay/v1" or req["operation"] != "portfolio-replay"
        or req["source_repository"] != "niknight1403/Nexusforge"
        or not isinstance(req["revision"], str) or not re.fullmatch(r"[a-f0-9]{40}", req["revision"])):
        raise ValueError("unexpected operation, project or revision")
    print(req["revision"])
except (OSError, ValueError):
    print("Invalid local replay request.", file=sys.stderr)
    sys.exit(2)
PY_REQUEST
)"
  shift 2
elif [[ "$1" != --request && $# == 4 ]]; then
  expected="$1"
  shift
else
  echo 'Supply either a full commit or --request FILE.' >&2; exit 2
fi
tool="$(realpath -- "$1")"
image="$2"
output="$(realpath -m -- "$3")"
[[ "$3" == *.json && "$3" != */ && ! -e "$3" && ! -L "$3" && ! -e "$output" && -d "$(dirname -- "$output")" ]] ||
  { echo 'Choose a new JSON path in an existing directory.' >&2; exit 2; }
case "$output" in "$source_dir"|"$source_dir"/*) echo 'Choose a receipt path outside the checkout.' >&2; exit 2 ;; esac
umask 077
root="$(cd -- "$(dirname -- "$0")" && pwd -P)"
work="$(mktemp -d)"
exec 3>&2
child=
cleanup() {
  if [[ -n "$child" ]]; then
    kill -TERM "$child" 2>/dev/null || true
    wait "$child" 2>/dev/null || true
  fi
  rm -rf -- "$work"
}
stop_replay() {
  printf 'Local portfolio replay cancelled. No success receipt written.\n' >&3
  exit "$1"
}
trap cleanup EXIT
trap 'stop_replay 130' INT
trap 'stop_replay 143' TERM
run_candidate() {
  local status=0
  bash "$root/dot-verify-go-candidate.sh" "$source_dir" "$1" "$tool" "$image" portfolio 3>&- &
  child=$!
  wait "$child" || status=$?
  child=
  return "$status"
}
[[ "$expected" =~ ^[a-f0-9]{40}$ && "$image" =~ ^sha256:[a-f0-9]{64}$ && -x "$tool" ]] ||
  { echo 'Expected a full commit, a trusted executable and an immutable local image ID.' >&2; exit 2; }
test "$(git -C "$source_dir" rev-parse --show-toplevel)" = "$source_dir"
test "$(git -C "$source_dir" rev-parse HEAD)" = "$expected" ||
  { echo 'Checkout commit does not match the authorized revision.' >&2; exit 2; }
test -z "$(git -C "$source_dir" status --porcelain --untracked-files=no)"
python3 - "$source_dir" "$expected" "$work" "$root/fixtures/local-qwen-nexus-portfolio-response.txt" <<'PY'
import hashlib, json, pathlib, re, subprocess, sys
checkout, revision, work = pathlib.Path(sys.argv[1]), sys.argv[2], pathlib.Path(sys.argv[3])
def git(*args):
    return subprocess.check_output(["git", "-C", str(checkout), *args], timeout=10)
def read_blob(path):
    entry = git("ls-tree", revision, "--", path).decode("utf-8").strip()
    match = re.fullmatch(r"100(?:644|755) blob ([a-f0-9]{40})\t" + re.escape(path), entry)
    assert match, "expected a regular committed source file"
    blob = match[1]
    assert int(git("cat-file", "-s", blob)) <= 131072, "source file too large"
    return git("cat-file", "blob", blob).decode("utf-8")
assert read_blob("go.mod").splitlines()[0] == "module github.com/niknight1403/Nexusforge"
source, tests = ("internal/portfolio/classification.go", "internal/portfolio/classification_test.go")
before = read_blob(source)
assert before.count('import "fmt"') == before.count('repo.FullName==""') == 1
raw = pathlib.Path(sys.argv[4]).read_bytes()
assert hashlib.sha256(raw).hexdigest() == "2bd3928304505b5fa27a3ddb189d1b2aac3998932c8a240590d3703440430339", "response does not match the recorded local inference"
match = re.fullmatch(rb'(strings\.[A-Z][a-zA-Z]*\(repo\.FullName\)=="") \[end of text\]\n{1,3}', raw)
assert match is not None, "unsafe or out-of-scope proposal format"
proposed = match[1].decode("ascii")
after = before.replace('import "fmt"', 'import ("fmt"; "strings")').replace('repo.FullName==""', proposed)
before_test = 'if _,err:=Classify(Repository{},nil);err==nil{t.Fatal("missing identity accepted")}'
assert read_blob(tests).count(before_test) == 1
test_edit = {"path": tests, "before": before_test, "after": before_test + '\n if _,err:=Classify(Repository{FullName:"  \\t  "},nil);err==nil{t.Fatal("blank identity accepted")}'}
(work / "baseline.json").write_text(json.dumps({"revision":revision,"edits":[test_edit]}))
(work / "candidate.json").write_text(json.dumps({"revision":revision,"edits":[{"path":source,"before":before,"after":after},test_edit]}))
PY
if run_candidate "$work/baseline.json" > "$work/baseline-result.json" 2> "$work/baseline-diagnostic"; then
  echo "Regression must fail without the candidate." >&2
  exit 1
fi
test ! -s "$work/baseline-result.json"
grep -Fxq 'Isolated test not verified: go_test_or_build_failed (status 1). No success receipt written.' "$work/baseline-diagnostic"
run_candidate "$work/candidate.json" > "$work/result.json"
test -z "$(git -C "$source_dir" status --porcelain --untracked-files=no)"
python3 - "$work/result.json" "$expected" "$output" <<'PY'
import hashlib, json, os, pathlib, sys, tempfile
r = json.loads(pathlib.Path(sys.argv[1]).read_text())
assert r["revision"] == sys.argv[2] and r["tested_package"] == "./internal/portfolio"
assert set(r["changed_paths"]) == {"internal/portfolio/classification.go","internal/portfolio/classification_test.go"}
assert r["tests_executed"] is True and r["publish_allowed"] is False and r["network"] == "none"
r.update({"source_repository": "niknight1403/Nexusforge", "source_scope": "actual_project_checkout",
          "baseline_nonzero": True, "source_checkout_unchanged": True, "edit_origin": "recorded_local_model_response",
          "model": "Qwen2.5-Coder-0.5B-Instruct-GGUF", "inference_runtime": "llama.cpp b13304 CPU",
          "response_sha256": "2bd3928304505b5fa27a3ddb189d1b2aac3998932c8a240590d3703440430339", "live_inference_in_ci": False})
output = pathlib.Path(sys.argv[3])
data = (json.dumps(r, sort_keys=True) + "\n").encode()
fd, temp = tempfile.mkstemp(prefix=".nexus-replay-", dir=output.parent)
try:
    with os.fdopen(fd, "wb") as stream:
        stream.write(data)
        stream.flush()
        os.fsync(stream.fileno())
    # Atomic no-overwrite publication, including if another file appears during testing.
    os.link(temp, output)
finally:
    os.unlink(temp)
print("Local receipt SHA-256:", hashlib.sha256(data).hexdigest())
PY
