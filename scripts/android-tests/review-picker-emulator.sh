#!/usr/bin/env bash
# Run only against the newly created disposable AOSP emulator in hosted CI.
set -euo pipefail
test "${GITHUB_ACTIONS:-}" = true
test "$#" = 2
apk="$(realpath "$1")"
evidence="$(realpath "$2")"
scriptdir="$(cd "$(dirname "$0")" && pwd)"
export ANDROID_SERIAL=emulator-5564
export ANDROID_AVD_HOME
ANDROID_AVD_HOME="$(mktemp -d)"
work="$(mktemp -d)"
emu_pid=""
server_pid=""
cleanup() {
  if [[ -n "$emu_pid" ]]; then
    kill "$emu_pid" 2>/dev/null || true
    wait "$emu_pid" 2>/dev/null || true
  fi
  if [[ -n "$server_pid" ]]; then
    kill "$server_pid" 2>/dev/null || true
    wait "$server_pid" 2>/dev/null || true
  fi
  rm -rf "$work" "$ANDROID_AVD_HOME"
}
trap cleanup EXIT
test -s "$apk"
test -d "$evidence"
export PATH="$ANDROID_HOME/platform-tools:$ANDROID_HOME/emulator:$ANDROID_HOME/cmdline-tools/latest/bin:$PATH"
test -z "$(adb devices | sed '1d; /^$/d')"
adb start-server
image='system-images;android-30;google_apis;x86_64'
if ! sdkmanager emulator "$image" </dev/null > "$evidence/sdk.log" 2>&1; then
  grep -E 'Skipping following packages|licenses or those|Warning:|Error:' "$evidence/sdk.log" | tail -15 >&2 || true
  exit 1
fi
avdmanager create avd --name nx-picker-ci --package "$image" --force <<< "no" > "$evidence/avd.log" 2>&1
emulator -avd nx-picker-ci -port 5564 -no-window -no-audio -no-snapshot \
  -no-boot-anim -gpu swiftshader_indirect > "$evidence/emulator.log" 2>&1 &
emu_pid=$!
boot() {
  local stage="$1" attempt state prop
  printf 'BOOT_STAGE=%s\n' "$stage" | tee -a "$evidence/boot.log"
  for attempt in {1..55}; do
    if ! kill -0 "$emu_pid" 2>/dev/null; then
      printf 'Emulator exited at %s\n' "$stage" >&2
      return 1
    fi
    state="$(timeout 4 adb get-state 2>/dev/null || true)"
    prop=""
    if [[ "$state" == device ]]; then
      prop="$(timeout 4 adb shell getprop sys.boot_completed 2>/dev/null | tr -d '\r' || true)"
      if [[ "$prop" == 1 ]]; then
        printf '%s ready\n' "$stage" | tee -a "$evidence/boot.log"
        return
      fi
    fi
    printf '%02d state=%s boot=%s\n' "$attempt" "${state:-absent}" "${prop:-unset}" >> "$evidence/boot.log"
    # The disposable runner was checked to have no other ADB devices.
    # After an offline reboot force the ADB server to re-establish transport.
    if [[ "$state" != device ]] && (( attempt == 6 || attempt == 16 )); then
      timeout 6 adb reconnect offline >> "$evidence/boot.log" 2>&1 || true
    fi
    sleep 2
  done
  tail -15 "$evidence/boot.log" >&2
  return 1
}
boot initial
test "$(adb shell getprop ro.kernel.qemu | tr -d '\r')" = 1
test "$(adb shell getprop ro.build.version.sdk | tr -d '\r')" = 30
# Separate one-run CA and server leaf. Neither private key enters evidence/APK.
openssl req -x509 -newkey rsa:2048 -nodes -days 1 -subj '/CN=NexusForge CI ephemeral CA' \
  -addext 'basicConstraints=critical,CA:TRUE' -addext 'keyUsage=critical,keyCertSign,cRLSign' \
  -keyout "$work/ca.key" -out "$work/ca.pem" 2>/dev/null
openssl req -new -newkey rsa:2048 -nodes -subj '/CN=127.0.0.1' \
  -keyout "$work/leaf.key" -out "$work/leaf.csr" 2>/dev/null
printf 'subjectAltName=IP:127.0.0.1\nextendedKeyUsage=serverAuth\nbasicConstraints=critical,CA:FALSE\n' > "$work/leaf.ext"
openssl x509 -req -days 1 -in "$work/leaf.csr" -CA "$work/ca.pem" -CAkey "$work/ca.key" \
  -CAcreateserial -extfile "$work/leaf.ext" -out "$work/leaf.pem" 2>/dev/null
# Build an explicitly separate fixture variant from this exact Git tree.
# The transient manifest and CA do not touch the checkout, ordinary APK, or AVD.
mkdir "$work/fixture-project"
git archive HEAD android-app | tar -xf - -C "$work/fixture-project"
project="$work/fixture-project/android-app"
debug="$project/app/src/debug"
test ! -e "$debug"
mkdir -p "$debug/res/xml" "$debug/res/raw"
cp "$work/ca.pem" "$debug/res/raw/nx_picker_ca.pem"
cat > "$debug/AndroidManifest.xml" <<'XML'
<manifest xmlns:android="http://schemas.android.com/apk/res/android">
    <application android:networkSecurityConfig="@xml/nx_picker_network" android:label="NexusForge Picker Fixture"
                 xmlns:tools="http://schemas.android.com/tools" tools:replace="android:label"/>
</manifest>
XML
cat > "$debug/res/xml/nx_picker_network.xml" <<'XML'
<network-security-config>
    <base-config cleartextTrafficPermitted="false"/>
    <domain-config cleartextTrafficPermitted="false">
        <domain includeSubdomains="false">127.0.0.1</domain>
        <trust-anchors><certificates src="@raw/nx_picker_ca"/></trust-anchors>
    </domain-config>
</network-security-config>
XML
cat >> "$project/app/build.gradle" <<'GRADLE'

android { buildTypes { debug { applicationIdSuffix '.pickerfixture' } } }
GRADLE
(cd "$project" && gradle --no-daemon assembleDebug) > "$evidence/fixture-gradle.log" 2>&1 || {
  tail -80 "$evidence/fixture-gradle.log" >&2
  exit 1
}
fixture_apk="$project/app/build/outputs/apk/debug/app-debug.apk"
test -s "$fixture_apk"
aapt="$ANDROID_HOME/build-tools/35.0.0/aapt"
"$aapt" dump badging "$fixture_apk" > "$evidence/fixture-package.txt"
grep -q "^package: name='dev.nexusforge.app.pickerfixture'" "$evidence/fixture-package.txt"
"$aapt" dump badging "$apk" > "$evidence/standard-package.txt"
grep -q "^package: name='dev.nexusforge.app'" "$evidence/standard-package.txt"
python3 -B - "$apk" "$fixture_apk" <<'PY'
import sys
import zipfile
original, fixture = (zipfile.ZipFile(p) for p in sys.argv[1:])
assert not any("nx_picker_ca" in n for n in original.namelist())
assert any("nx_picker_ca" in n for n in fixture.namelist())
PY
adb shell cmd connectivity airplane-mode enable
adb shell svc wifi disable
adb shell svc data disable
test "$(adb shell settings get global airplane_mode_on | tr -d '\r')" = 1
offline() {
  local stage="$1" attempt
  for attempt in {1..15}; do
    adb shell dumpsys connectivity | tr -d '\r' > "$evidence/connectivity-$stage.txt"
    if grep -Eq '^ *Active default network: none *$' "$evidence/connectivity-$stage.txt"; then
      printf 'No default network (%s)\n' "$stage"
      return
    fi
    sleep 1
  done
  printf 'Default network still active (%s)\n' "$stage" >&2
  return 1
}
offline before-app
adb shell input keyevent 82
python3 -B "$scriptdir/review-picker-https-fixture.py" --cert "$work/leaf.pem" \
  --key "$work/leaf.key" --seed-directory "$work/seed" --port 19443 \
  > "$work/url" 2> "$evidence/fixture-http.log" &
server_pid=$!
for _ in {1..50}; do [[ -s "$work/url" ]] && break; sleep .1; done
test "$(head -n1 "$work/url")" = https://127.0.0.1:19443
curl --noproxy '*' -fsS --cacert "$work/ca.pem" --max-time 5 https://127.0.0.1:19443/ > /dev/null
adb reverse tcp:19443 tcp:19443
# Seed actual typed local Downloads documents in the disposable emulator.
# A raw file plus a broadcast does not prove the picker's provider knows
# the MIME or serves the expected bytes. Verify both before any UI actions.
downloads='content://media/external_primary/downloads'
for name in proof-match.json proof-mismatch.json; do
  adb shell -T content insert --uri "$downloads" \
    --bind "_display_name:s:$name" --bind mime_type:s:application/json \
    --bind relative_path:s:Download/ --bind is_pending:i:1
  query() {
    adb shell -T content query --uri "$1" \
      --projection '_id:_display_name:mime_type:is_pending' \
      --where "\"_display_name='$name'\"" | tr -d '\r'
  }
  row="$(query "$downloads?includePending=1")"
  expected='^Row: 0 _id=([0-9]+), _display_name=([^,]+), mime_type=application/json, is_pending=1$'
  [[ "$row" =~ $expected && "${BASH_REMATCH[2]}" == "$name" ]] || {
    printf 'No unique pending application/json record: %s\n' "$row" >&2
    exit 1
  }
  uri="$downloads/${BASH_REMATCH[1]}"
  adb shell -T content write --uri "$uri" < "$work/seed/$name"
  adb shell -T content update --uri "$uri" --bind is_pending:i:0
  reported="$(query "$downloads")"
  test "$reported" = "${row%, is_pending=1}, is_pending=0"
  adb exec-out content read --uri "$uri" > "$work/readback.json"
  cmp "$work/seed/$name" "$work/readback.json"
  printf '%s; ' "$reported" >> "$evidence/typed-downloads.txt"
  sha256sum "$work/readback.json" | awk '{print $1}' >> "$evidence/typed-downloads.txt"
done
sha256sum "$apk" | cut -d' ' -f1 > "$evidence/standard-apk-sha256.txt"
sha256sum "$fixture_apk" | cut -d' ' -f1 > "$evidence/fixture-apk-sha256.txt"
printf '%s\n' 'Temporary debug fixture with app-local loopback CA; not the standard APK.' > "$evidence/scope.txt"
printf '%s\n' "$GITHUB_SHA" > "$evidence/testmerge-revision.txt"
adb install "$apk" | tee "$evidence/install.txt"
grep -Fx Success "$evidence/install.txt"
adb install "$fixture_apk" | tee "$evidence/fixture-install.txt"
grep -Fx Success "$evidence/fixture-install.txt"
adb shell am start -W -n dev.nexusforge.app.pickerfixture/dev.nexusforge.app.MainActivity > "$evidence/start.txt"
python3 -B "$scriptdir/review-picker-native-ui.py" "$evidence"
offline after-ui
adb logcat -d -b crash > "$evidence/crash.txt"
! grep -F 'Process: dev.nexusforge.app.pickerfixture,' "$evidence/crash.txt"
echo 'PASS native Android picker fixture: TLS fixture, matching bytes, wrong digest and cancellation.'
