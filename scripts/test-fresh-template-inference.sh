#!/usr/bin/env bash
# Real pinned CPU inference, then the existing networkless red/green Go tests.
set -euo pipefail
unset PYTHONOPTIMIZE
[[ $# == 5 ]]
root="$(git rev-parse --show-toplevel)"
rev="$(git -C "$root" rev-parse HEAD)"
[[ "$rev" == "${GITHUB_SHA:-}" && "$rev" =~ ^[0-9a-f]{40}$ ]]
work="$(mktemp -d)"
trap 'rm -rf -- "$work"' EXIT
[[ $(id -u) != 0 ]]
for path in "$3" "$4" "$5"; do
  [[ "$path" == *.json && ! -e "$path" && ! -L "$path" && -d "$(dirname -- "$path")" ]]
done
curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' \
  --retry 1 --max-time 100 --max-filesize 31457280 \
  'https://github.com/ggml-org/llama.cpp/releases/download/b13304/llama-b13304-bin-ubuntu-x64.tar.gz' \
  -o "$work/runtime.tgz"
curl --fail --silent --show-error --location --proto '=https' --proto-redir '=https' \
  --retry 1 --max-time 180 --max-filesize 576716800 \
  'https://huggingface.co/Qwen/Qwen2.5-Coder-0.5B-Instruct-GGUF/resolve/ebb2015119c907b064c512bf053e945850b5875f/qwen2.5-coder-0.5b-instruct-q4_k_m.gguf' \
  -o "$work/model.gguf"
printf '{"schema":"nexusforge-local-replay/v1","operation":"portfolio-template-replay","source_repository":"niknight1403/Nexusforge","revision":"%s"}\n' "$rev" > "$work/request.json"
# Root creates only the network namespace. The recorder and model run as the normal runner user.
sudo --non-interactive /usr/bin/unshare --net -- \
  /usr/bin/setpriv --reuid "$(id -u)" --regid "$(id -g)" --clear-groups --no-new-privs -- \
  /usr/bin/env -i PATH=/usr/bin:/bin HOME="$work" /usr/bin/python3 -I -B - \
  "$(id -u)" "$root" "$work" "$3" <<'PY'
import os,pathlib,runpy,socket,sys
uid,root,work,output=sys.argv[1:]
if not (os.getuid()==os.geteuid()==int(uid) and int(uid)!=0
        and not os.getgroups()
        and [name for _,name in socket.if_nameindex()]==["lo"]
        and not any(line.split("\t")[1:2]==["00000000"]
                    for line in pathlib.Path("/proc/net/route").read_text().splitlines()[1:])):
    sys.exit("Inference isolation not established")
recorder = str(pathlib.Path(root)/"scripts/dot-record-template-proposal.py")
sys.argv=[recorder,"--record-template","--checkout",root,"--request",work+"/request.json",
          "--runtime-archive",work+"/runtime.tgz","--model",work+"/model.gguf","--new-proposal",output]
runpy.run_path(recorder, run_name="__main__")
PY
sha="$(sha256sum "$3" | cut -d' ' -f1)"
bash "$root/scripts/dot-replay-portfolio.sh" --run-local-portfolio-replay "$root" \
  --request "$work/request.json" "$1" "$2" "$4" --proposal "$3" "$sha"
python3 -B - "$3" "$4" "$5" "$rev" "$sha" <<'PY'
import hashlib,json,pathlib,sys
pp,rp,output=map(pathlib.Path,sys.argv[1:4])
rev,digest=sys.argv[4:]
proposal=json.loads(pp.read_bytes())
raw=rp.read_bytes()
receipt=json.loads(raw)
assert proposal["revision"]==receipt["revision"]==rev
assert proposal["state"]=="proposal_unverified" and not proposal["applied"] and not proposal["tests_executed"]
assert receipt["edit_origin"]=="locally_supplied_proposal" and receipt["input_proposal_sha256"]==digest
assert proposal["response_sha256"]==receipt["response_sha256"]
assert receipt["baseline_nonzero"] and receipt["source_checkout_unchanged"] and receipt["tests_executed"]
assert receipt["network"]=="none" and receipt["tested_package"]=="./internal/portfolio" and not receipt["publish_allowed"]
with output.open("x") as stream:
    json.dump(dict(revision=rev,event="pinned_cpu_inference_then_isolated_go_tests",inference_network="namespace_loopback_only",
                   proposal_sha256=digest,receipt_sha256=hashlib.sha256(raw).hexdigest(),
                   model_response_sha256=receipt["response_sha256"],publish_allowed=False),stream,sort_keys=True)
    stream.write("\n")
PY
echo 'PASS fresh pinned CPU proposal passed the actual isolated Go regression; no source application or publishing.'
