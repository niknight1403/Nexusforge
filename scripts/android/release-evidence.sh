#!/usr/bin/env bash
# Run only against the verified build output of the current CI checkout.
set -euo pipefail
apk="${1:?APK required}"
cert="${2:?Expected certificate SHA-256 required}"
revision="${3:?Expected source revision required}"
[[ "$revision" =~ ^[0-9a-f]{40}$ && "$(git rev-parse HEAD)" == "$revision" ]] || {
  echo 'Release evidence source revision mismatch.' >&2
  exit 1
}
dir=$(dirname -- "$apk")
name=$(basename -- "$apk")
[[ "$name" == 'NexusForge-v0.7.1-release.apk' ]]
bash "$(dirname -- "${BASH_SOURCE[0]}")/verify-release-apk.sh" "$apk" "$cert"
cert="${cert//:/}"
apk_sha=$(sha256sum <"$apk")
apk_sha="${apk_sha%% *}"
printf '%s  %s\n' "$apk_sha" "$name" >"$dir/SHA256SUMS"
jq -n --arg revision "$revision" --arg name "$name" --arg apk_sha "$apk_sha" --arg certificate "${cert,,}" \
  '{source_revision:$revision,package_name:"dev.nexusforge.app",version_name:"0.7.1",version_code:8,apk:$name,apk_sha256:$apk_sha,signing_certificate_sha256:$certificate}' \
  >"$dir/RELEASE-EVIDENCE.json"
