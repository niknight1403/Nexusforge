#!/usr/bin/env bash
# Replay only the recorded output of the locally executed model, not an inference service.
set -euo pipefail
tool="$(realpath "$1")"
image="$2"
root="$(cd -- "$(dirname -- "$0")" && pwd -P)"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
cd "$work"
git init -q --template=
cat > go.mod <<'GO'
module fixture.test/modelcandidate

go 1.23
GO
cat > label.go <<'GO'
package display

import "strings"

func Label(name string) string {
    return strings.ToLower(name)
}
GO
cat > label_test.go <<'GO'
package display

import "testing"

func TestDisplayLabel(t *testing.T) {
    for _, tt := range [][2]string{{"  MiXeD  Case  ", "MiXeD  Case"}, {"\u00a0Äpfel\u2003", "Äpfel"}, {"\t\n", ""}} {
        if Label(tt[0]) != tt[1] {
            t.Fatal("display label must preserve case and inner spaces")
        }
    }
}
GO
git add .
git -c user.name=Fixture -c user.email=fixture@example.test commit -qm fixture
rev="$(git rev-parse HEAD)"
python3 - "$rev" "$root/fixtures/local-qwen-go-label-response.txt" <<'PY'
import hashlib, json, pathlib, re, sys
response = pathlib.Path(sys.argv[2]).read_bytes()
assert hashlib.sha256(response).hexdigest() == "d457970935cff25c78f5c2efef727541a8e0134b1ad603d033c7498bd86e324d"
match = re.fullmatch(rb"(return strings\.[A-Z][a-zA-Z]*\(name\)) \[end of text\]\n{1,3}", response)
assert match is not None, "outside the fixture's single-expression scope"
pathlib.Path("model-edit.json").write_text(json.dumps({
    "revision": sys.argv[1],
    "edits": [{"path":"label.go", "before":"return strings.ToLower(name)", "after":match[1].decode("ascii")}],
}))
PY
bash "$root/dot-verify-go-candidate.sh" "$work" model-edit.json "$tool" "$image" > verified-model-edit.json
git diff --exit-code HEAD --
test "$(git rev-parse HEAD)" = "$rev"
python3 - "$rev" "$image" "$NX_RUNNER_MODEL_EVIDENCE_OUT" <<'PY'
import json, pathlib, sys
r = json.loads(pathlib.Path("verified-model-edit.json").read_text())
assert r["revision"] == sys.argv[1] and r["image_id"] == sys.argv[2]
assert r["changed_paths"] == ["label.go"] and r["state"] == "isolated_go_test_passed"
assert r["tests_executed"] is True and r["network"] == "none" and r["publish_allowed"] is False
r.update({
    "mode": "recorded_local_inference_replay",
    "model": "Qwen/Qwen2.5-Coder-0.5B-Instruct-GGUF",
    "model_revision": "ebb2015119c907b064c512bf053e945850b5875f",
    "model_sha256": "1d9614638d18024d0fbb36575a15f1302a3adf044df10345688ec4f6e1c4ff32",
    "response_sha256": "d457970935cff25c78f5c2efef727541a8e0134b1ad603d033c7498bd86e324d",
    "project_kind": "synthetic_go_fixture",
    "live_inference_in_ci": False,
})
pathlib.Path(sys.argv[3]).write_text(json.dumps(r, sort_keys=True) + "\n")
PY
