#!/usr/bin/env bash
# The JSON below is a transport fixture, not an inference run.
set -eu
[[ $# == 2 ]]
root="$(git rev-parse --show-toplevel)"
rev="$(git rev-parse HEAD)"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
python3 -B - "$work" "$root" "$rev" <<'PY'
import json,pathlib,runpy,sys
work,root,rev=map(pathlib.Path,sys.argv[1:])
rev=str(rev)
rec=runpy.run_path(str(root/"scripts/dot-record-template-proposal.py"))
expression='strings.TrimSpace(content)==""'
doc=dict(state="proposal_unverified", operation=rec["OPERATION"], source_repository=rec["REPO"],
         revision=rev, source_sha256=rec["committed_template"](root,rev), expression=expression,
         model_sha256=rec["MODEL_SHA"], runtime_archive_sha256=rec["RUNTIME_SHA"], prompt_sha256=rec["PROMPT_SHA"],
         grammar_sha256=rec["GRAMMAR_SHA"], response_sha256=rec["digest"]((expression+"\n").encode()),
         inference="fresh_local_cpu", tests_executed=False, applied=False, publish_allowed=False)
(work/"request.json").write_text(json.dumps(dict(schema="nexusforge-local-replay/v1",operation=rec["OPERATION"],
                                                source_repository=rec["REPO"],revision=rev)))
(work/"valid.json").write_text(json.dumps(doc))
for key,value in dict(revision="0"*40, source_sha256="0"*64, publish_allowed=0,
                      expression='strings.Clone(content)==""', state="verified").items():
    (work/(key+".json")).write_text(json.dumps(dict(doc, **{key:value})))
bad='strings.Clone(content)==""'
(work/"wrong-answer.json").write_text(json.dumps(dict(doc,expression=bad,response_sha256=rec["digest"]((bad+"\n").encode()))))
PY
digest() { sha256sum "$1" | cut -d' ' -f1; }
runner=(bash "$root/scripts/dot-replay-portfolio.sh" --run-local-portfolio-replay "$root" --request "$work/request.json" "$1" "$2")
for invalid in revision source_sha256 publish_allowed expression state; do
  file="$work/$invalid.json"
  if "${runner[@]}" "$work/receipt.json" --proposal "$file" "$(digest "$file")"; then exit 1; fi
  test ! -e "$work/receipt.json"
done
if "${runner[@]}" "$work/receipt.json" --proposal "$work/valid.json" "$(digest "$work/revision.json")"; then exit 1; fi
test ! -e "$work/receipt.json"
# Well-formed but incorrect model expression must fail the real isolated regression.
if "${runner[@]}" "$work/receipt.json" --proposal "$work/wrong-answer.json" "$(digest "$work/wrong-answer.json")" 2>"$work/wrong-diagnostic"; then exit 1; fi
grep -Fxq 'Isolated test not verified: go_test_or_build_failed (status 1). No success receipt written.' "$work/wrong-diagnostic"
test ! -e "$work/receipt.json"
out="${NX_SUPPLIED_PROPOSAL_EVIDENCE_OUT:-$work/receipt.json}"
sha="$(digest "$work/valid.json")"
"${runner[@]}" "$out" --proposal "$work/valid.json" "$sha"
python3 - "$out" "$sha" "$rev" <<'PY'
import json,pathlib,sys
r=json.loads(pathlib.Path(sys.argv[1]).read_text())
assert r["input_proposal_sha256"]==sys.argv[2] and r["revision"]==sys.argv[3]
assert r["edit_origin"]=="locally_supplied_proposal" and r["inference_provenance"]=="supplied_not_attested"
assert r["tests_executed"] and r["baseline_nonzero"] and r["source_checkout_unchanged"]
assert r["tested_package"]=="./internal/portfolio" and r["network"]=="none"
assert not r["publish_allowed"] and not r["live_inference_in_ci"]
PY
echo 'PASS isolated template regression verified supplied proposal fixture; no inference in CI.'
