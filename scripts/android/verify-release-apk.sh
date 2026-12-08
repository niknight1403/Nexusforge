#!/usr/bin/env bash
set -euo pipefail
apk="${1:?APK required}"
fingerprint="${2:?SHA-256 signing certificate fingerprint required}"
fingerprint="${fingerprint//:/}"
sdk="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-}}"
tools="${sdk:?Android SDK required}/build-tools/35.0.0"
[[ "$fingerprint" =~ ^[[:xdigit:]]{64}$ ]]
[[ -s "$apk" ]]
certificate=$("$tools/apksigner" verify --print-certs "$apk")
actual=$(awk -F': ' '/^Signer #[0-9]+ certificate SHA-256 digest: /{print $2}' <<<"$certificate")
[[ "${actual,,}" == "${fingerprint,,}" ]] || { echo 'APK signing certificate mismatch.' >&2; exit 1; }
badging=$("$tools/aapt" dump badging "$apk")
grep -q "^package: name='dev.nexusforge.app' versionCode='8' versionName='0.7.1'" <<<"$badging"
if grep -q '^application-debuggable' <<<"$badging"; then
  echo 'Debuggable APK is not distributable.' >&2
  exit 1
fi
printf 'Verified NexusForge 0.7.1 release APK; certificate SHA-256: %s\n' "$actual"
