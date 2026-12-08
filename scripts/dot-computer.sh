#!/usr/bin/env bash
# Explicitly selected local checkouts, fixed commands, no external Docker host.
set -euo pipefail
usage() { printf 'Usage: %s {status|files|diff} PATH [PATH [PATH]]\n' "$0" >&2; exit 2; }
(( $# >= 2 && $# <= 4 )) || usage
operation="$1"; shift
case "$operation" in status|files|diff) ;; *) usage ;; esac
command -v docker >/dev/null || { echo 'Local Docker unavailable.' >&2; exit 1; }
endpoint="$(docker context inspect --format '{{.Endpoints.docker.Host}}')" || exit 1
[[ "$endpoint" == unix://* ]] || { echo 'Only a local Unix Docker context is allowed.' >&2; exit 1; }
if [[ -n "${DOCKER_HOST:-}" && "$DOCKER_HOST" != "$endpoint" ]]; then
  echo 'A Docker host override is not allowed.' >&2; exit 1
fi
docker image inspect nexusforge-dot-inspector:local >/dev/null 2>&1 ||
  { echo 'Build the local DOT image first. See README.' >&2; exit 1; }
paths=()
for selected in "$@"; do
  path="$(cd -- "$selected" && pwd -P)" || usage
  [[ "$path" != / && "$path" != *[,\"$'\r\n']* && -d "$path/.git" && ! -L "$path/.git" ]] || usage
  paths+=("$path")
done
for path in "${paths[@]}"; do
  printf '\nDOT inspection: %s\n' "$operation"
  docker run --pull=never --rm --init --network none --read-only --cap-drop=ALL \
    --security-opt=no-new-privileges:true --pids-limit=64 --memory=256m --cpus=1 \
    --tmpfs /tmp:rw,noexec,nosuid,nodev,size=16m \
    --mount "type=bind,src=$path,dst=/workspace,readonly,bind-recursive=readonly" \
    nexusforge-dot-inspector:local "$operation"
done
