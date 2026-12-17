#!/usr/bin/env bash
# Fixed-command test of an explicit local candidate. Never pushes or merges.
set -euo pipefail
(( $# == 4 || $# == 5 )) || { echo 'Usage: dot-verify-go-candidate.sh CHECKOUT EDITS_JSON NEXUS_CHANGE_BINARY LOCAL_GO_IMAGE_ID [portfolio]' >&2; exit 2; }
source_dir="$(cd -- "$1" && pwd -P)"
manifest="$(realpath -- "$2")"
candidate_tool="$(realpath -- "$3")"
image="$4"
case "${5:-all}" in
  all) package_scope=./... ;;
  portfolio) package_scope=./internal/portfolio ;;
  *) echo "Unsupported Go package scope." >&2; exit 2 ;;
esac
[[ "$image" =~ ^sha256:[a-f0-9]{64}$ ]] || { echo 'Use an explicitly prepared immutable local image ID.' >&2; exit 2; }
command -v docker >/dev/null || { echo 'Local Docker unavailable; no project tests were executed.' >&2; exit 1; }
endpoint="$(docker context inspect --format '{{.Endpoints.docker.Host}}')"
[[ "$endpoint" == unix://* && -z "${DOCKER_CONTEXT:-}" && ( -z "${DOCKER_HOST:-}" || "$DOCKER_HOST" == "$endpoint" ) ]] ||
  { echo 'A local Docker socket is required.' >&2; exit 1; }
docker --host "$endpoint" image inspect "$image" >/dev/null
script_dir="$(cd -- "$(dirname -- "$0")" && pwd -P)"
work="$(mktemp -d)"
name="nexus-go-$(basename "$work" | tr -cd A-Za-z0-9)"
run_pid=
cleanup() {
  if [[ -n "$run_pid" ]]; then
    kill -TERM "$run_pid" 2>/dev/null || true
    wait "$run_pid" 2>/dev/null || true
  fi
  timeout 8s docker --host "$endpoint" rm -f "$name" >/dev/null 2>&1 || true
  rm -rf -- "$work"
}
cancel() {
  printf 'Isolated test cancelled. No success receipt written.\n' >&2
  exit "$1"
}
trap cleanup EXIT
trap 'cancel 130' INT
trap 'cancel 143' TERM
mkdir -m 755 "$work/stage"
umask 022
"$candidate_tool" -checkout "$source_dir" < "$manifest" > "$work/prepared.json"
chmod 600 "$work/prepared.json"
revision="$(python3 - "$work" <<'PY'
import hashlib, json, pathlib, re, sys
root = pathlib.Path(sys.argv[1])
r = json.loads((root / "prepared.json").read_text())
assert re.fullmatch("[a-f0-9]{40}", r["revision"]) and r["state"] == "candidate_unverified"
assert r["tests_executed"] is False
assert all(p.endswith(".go") for p in r["changed_paths"])
patch = r["patch"].encode("utf-8")
assert hashlib.sha256(patch).hexdigest() == r["patch_sha256"]
(root / "candidate.patch").write_bytes(patch)
(root / "candidate.patch").chmod(0o600)
print(r["revision"])
PY
)"
timeout 15s python3 -B "$script_dir/dot_stage_go.py" "$source_dir" "$revision" "$work/stage"
(
  cd "$work/stage"
  env -i PATH="$PATH" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_CEILING_DIRECTORIES="$work" \
    git apply --no-index --check "$work/candidate.patch"
  env -i PATH="$PATH" GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null GIT_CEILING_DIRECTORIES="$work" \
    git apply --no-index "$work/candidate.patch"
)
# No inherited environment, project credentials, home directory or Docker
# socket enter the guest. Logs from candidate code are never published.
status=0
timeout --kill-after=5s 120s docker --host "$endpoint" run --name "$name" --rm --pull=never --init \
  --network none --read-only --cap-drop=ALL --security-opt=no-new-privileges:true \
  --user 65532:65532 --pids-limit 96 --memory 768m --cpus 1 --log-driver none \
  --tmpfs /tmp:rw,nosuid,nodev,exec,size=256m --workdir /work \
  --mount "type=bind,src=$work/stage,dst=/work,readonly,bind-propagation=rprivate,bind-recursive=readonly" \
  -e HOME=/tmp -e TMPDIR=/tmp -e GOCACHE=/tmp/go-cache -e GOPATH=/tmp/go \
  -e GOENV=off -e GOTOOLCHAIN=local -e GOPROXY=off -e GOSUMDB=off -e CGO_ENABLED=0 \
  --entrypoint /go/bin/go "$image" test -p=2 -timeout=40s "$package_scope" >/dev/null 2>&1 &
run_pid=$!
wait "$run_pid" || status=$?
run_pid=
if (( status != 0 )); then
  # Only fixed categories and numeric status; never emit Docker or test logs.
  case "$status" in
    1) reason=go_test_or_build_failed ;;
    124) reason=wall_clock_limit ;;
    125) reason=container_setup_failed ;;
    126|127) reason=go_entrypoint_unavailable ;;
    137) reason=container_killed ;;
    *) reason=runtime_or_test_failed ;;
  esac
  printf 'Isolated test not verified: %s (status %d). No success receipt written.\n' "$reason" "$status" >&2
  exit 1
fi
python3 - "$work/prepared.json" "$image" "$package_scope" <<'PY'
import json, sys
r = json.load(open(sys.argv[1]))
print(json.dumps({
    "revision": r["revision"], "patch_sha256": r["patch_sha256"], "changed_paths": r["changed_paths"],
    "state": "isolated_go_test_passed", "tests_executed": True,
    "network": "none", "image_id": sys.argv[2], "publish_allowed": False,
    "tested_package": sys.argv[3],
}))
PY
