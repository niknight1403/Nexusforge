#!/usr/bin/env bash
# Replay only the recorded whitespace-validation proposal; never change the checkout.
set -euo pipefail
[[ $# == 2 && -n "${NX_TEMPLATE_EVIDENCE_OUT:-}" ]]
root="$(git rev-parse --show-toplevel)"
revision="$(git -C "$root" rev-parse HEAD)"
scripts="$(cd -- "$(dirname -- "$0")" && pwd -P)"
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
python3 - "$revision" "$work" <<'PY'
import json,pathlib,sys
revision, tmp = sys.argv[1:]
request = dict(schema="nexusforge-local-replay/v1", operation="portfolio-template-replay",
               source_repository="niknight1403/Nexusforge", revision=revision)
for name, data in [("valid", request), ("invalid", dict(request, command="external-command"))]:
    pathlib.Path(tmp, name+".json").write_text(json.dumps(data))
PY
if bash "$scripts/dot-replay-portfolio.sh" --run-local-portfolio-replay "$root" --request "$work/invalid.json" "$1" "$2" "$work/unexpected.json"; then
  echo 'Unexpected replay fields must be rejected.' >&2
  exit 1
fi
test ! -e "$work/unexpected.json"
bash "$scripts/dot-replay-portfolio.sh" --run-local-portfolio-replay "$root" --request "$work/valid.json" "$1" "$2" "$NX_TEMPLATE_EVIDENCE_OUT"
python3 - "$NX_TEMPLATE_EVIDENCE_OUT" "$revision" <<'PY'
import json,sys
with open(sys.argv[1], encoding="utf-8") as file:
    receipt=json.load(file)
assert receipt["operation"] == "portfolio-template-replay" and receipt["revision"] == sys.argv[2]
assert receipt["baseline_nonzero"] and receipt["source_checkout_unchanged"]
assert receipt["network"] == "none" and receipt["publish_allowed"] is False
PY
echo 'PASS offline model replay rejects blank templates and preserves formatted content.'
