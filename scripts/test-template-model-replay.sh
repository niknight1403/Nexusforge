#!/usr/bin/env bash
# Replay only the recorded whitespace-validation proposal; never change the checkout.
set -euo pipefail
[[ $# == 2 && -n "${NX_TEMPLATE_EVIDENCE_OUT:-}" ]]
root="$(git rev-parse --show-toplevel)"
revision="$(git -C "$root" rev-parse HEAD)"
tool="$(realpath -- "$1")"
image="$2"
scripts="$(cd -- "$(dirname -- "$0")" && pwd -P)"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
[[ -z "$(git -C "$root" status --porcelain --untracked-files=no)" ]]
python3 -B - "$root" "$revision" "$work" "$scripts/fixtures/local-qwen-nexus-template-response.txt" <<'PY'
import hashlib, json, pathlib, re, subprocess, sys
root, revision, work, fixture = sys.argv[1:]
def blob(name):
    oid = subprocess.check_output(["git", "-C", root, "rev-parse", f"{revision}:{name}"], text=True, timeout=5).strip()
    size = int(subprocess.check_output(["git", "-C", root, "cat-file", "-s", oid], timeout=5))
    assert 0 < size < 4096
    return subprocess.check_output(["git", "-C", root, "cat-file", "blob", oid], timeout=5).decode("utf-8")
assert blob("go.mod").splitlines()[0] == "module github.com/niknight1403/Nexusforge"
source, tests = "internal/portfolio/templates.go", "internal/portfolio/templates_test.go"
before = blob(source)
assert before.count('content==""') == 1 and before.count(' "sort"') == 1
raw = pathlib.Path(fixture).read_bytes()
assert hashlib.sha256(raw).hexdigest() == "fa23640d75adcc9ed649bea73c3575cc95f1d499f8baf1f3d5e4acae6705a49f"
match = re.fullmatch(rb'(strings\.(?:TrimSpace|ToLower|ToUpper|Clone)\(content\)=="")\n\n> EOF by user\n\n\n', raw)
assert match is not None, "out-of-scope expression"
after = before.replace(' "sort"', ' "sort"\n "strings"').replace('content==""', match[1].decode("ascii"))
old_test = 'if _,err:=PlanTemplates(map[string]bool{},map[string]string{"README.md":""});err==nil{t.Fatal("empty template accepted")}'
assert blob(tests).count(old_test) == 1
extra = '''
 for _, blank := range []string{" ", "\\t\\n", "\\u00a0\\u2003"} {
  if _, err := PlanTemplates(map[string]bool{}, map[string]string{"README.md": blank}); err == nil {
   t.Fatalf("blank content accepted: %q", blank)
  }
 }
 original := "  # Introduction \\n\\t"
 got, err := PlanTemplates(map[string]bool{}, map[string]string{"README.md": original})
 if err != nil || len(got) != 1 || got[0].Content != original {
  t.Fatalf("valid formatting changed: %v %v", got, err)
 }
'''
edit = dict(path=tests, before=old_test, after=old_test+extra)
for name, edits in [("baseline", [edit]), ("candidate", [dict(path=source,before=before,after=after),edit])]:
    pathlib.Path(work,name+".json").write_text(json.dumps(dict(revision=revision,edits=edits)))
PY
if bash "$scripts/dot-verify-go-candidate.sh" "$root" "$work/baseline.json" "$tool" "$image" portfolio > "$work/negative.json" 2> "$work/negative.err"; then
  echo 'The unmodified template planner unexpectedly passed.' >&2
  exit 1
fi
test ! -s "$work/negative.json"
grep -Fxq 'Isolated test not verified: go_test_or_build_failed (status 1). No success receipt written.' "$work/negative.err"
bash "$scripts/dot-verify-go-candidate.sh" "$root" "$work/candidate.json" "$tool" "$image" portfolio > "$work/result.json"
[[ -z "$(git -C "$root" status --porcelain --untracked-files=no)" ]]
python3 -B - "$work/result.json" "$NX_TEMPLATE_EVIDENCE_OUT" <<'PY'
import json, sys
with open(sys.argv[1], encoding="utf-8") as inp:
    receipt = json.load(inp)
assert receipt["changed_paths"] == ["internal/portfolio/templates.go", "internal/portfolio/templates_test.go"]
receipt.update(source_repository="niknight1403/Nexusforge", source_checkout_unchanged=True, baseline_nonzero=True,
               edit_origin="recorded_local_model_response", live_inference_in_ci=False,
               response_sha256="fa23640d75adcc9ed649bea73c3575cc95f1d499f8baf1f3d5e4acae6705a49f",
               prompt_sha256="efcd1818c952dbeb74dd86199df9f063b502221b6024d74eba38c710b8d0ec95",
               grammar_sha256="2813d9fa7752f3463569ae0fa21920de6a49d550ecb4e8f96bfd4b8f501e09a8",
               model_sha256="1d9614638d18024d0fbb36575a15f1302a3adf044df10345688ec4f6e1c4ff32")
with open(sys.argv[2], "x", encoding="utf-8") as out:
    json.dump(receipt, out, sort_keys=True)
    out.write("\n")
PY
echo 'PASS offline model replay rejects blank templates and preserves formatted content.'
