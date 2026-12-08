#!/bin/sh
set -eu
export GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_SYSTEM=/dev/null GIT_CONFIG_GLOBAL=/dev/null HOME=/tmp
test -d /workspace/.git
# Use a fresh Git metadata directory without the checkout's config, hooks,
# remotes, or filters. The original workspace and object store stay read-only.
meta="$(mktemp -d)"
trap 'rm -rf -- "$meta"' EXIT
git init -q --bare "$meta"
test -f /workspace/.git/HEAD && test ! -L /workspace/.git/HEAD
cp -- /workspace/.git/HEAD "$meta/HEAD"
for file in index packed-refs; do
    if [ -f "/workspace/.git/$file" ] && [ ! -L "/workspace/.git/$file" ]; then
        cp -- "/workspace/.git/$file" "$meta/$file"
    fi
done
if [ -d /workspace/.git/refs ] && [ ! -L /workspace/.git/refs ]; then
    cp -PR -- /workspace/.git/refs/. "$meta/refs/"
fi
export GIT_DIR="$meta" GIT_WORK_TREE=/workspace GIT_OBJECT_DIRECTORY=/workspace/.git/objects
git_safe() {
    timeout 20 git --no-pager --no-optional-locks -c core.bare=false \
        -c core.hooksPath=/dev/null -c core.fsmonitor=false -c core.quotePath=true \
        -c core.untrackedCache=false "$@"
}
out="$meta/output"
case "${1:-}" in
  status)
    git_safe status --short --branch --ignore-submodules=all >"$out" ;;
  files)
    git_safe ls-tree --full-tree -r --name-only HEAD >"$out" ;;
  diff)
    git_safe diff --no-ext-diff --no-textconv --stat --ignore-submodules=all HEAD >"$out" ;;
  *) exit 2 ;;
esac
head -n 500 "$out"
