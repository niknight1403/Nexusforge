"""Drive the real NexusForge WebView and DocumentsUI via the test emulator."""
from pathlib import Path
import re
import subprocess
import sys
import time
import xml.etree.ElementTree as ET

DEVICE = "emulator-5564"
APP = "dev.nexusforge.app.pickerfixture"
EVIDENCE = Path(sys.argv[1])


def adb(*args, timeout=16):
    return subprocess.check_output(["adb", "-s", DEVICE, *args], timeout=timeout)


def hierarchy(step):
    remote = "/sdcard/nexus-picker-probe.xml"
    adb("shell", "uiautomator", "dump", remote)
    data = adb("exec-out", "cat", remote)
    (EVIDENCE / f"{step}.xml").write_bytes(data)
    return ET.fromstring(data)


def xml(step):
    return list(hierarchy(step).iter("node"))


def exact(value, package):
    return lambda n: n.get("package") == package and value in (n.get("text"), n.get("content-desc"))


def server_submit(n):
    return (n.get("package") == APP and n.get("resource-id") == "android:id/button1"
            and n.get("enabled") == "true" and n.get("clickable") == "true"
            and n.get("text", "").casefold() == "verbinden")


def documents(n):
    return n.get("package", "").endswith(".documentsui")


def wait_node(step, predicate, duration=35):
    start = time.monotonic()
    while time.monotonic() - start < duration:
        try:
            visible = [n for n in xml(step) if predicate(n)]
        except (ET.ParseError, subprocess.SubprocessError):
            visible = []
        if visible:
            return visible[0]
        time.sleep(0.5)
    formatter = ", ".join(sorted(set(n.get("text", "") for n in xml(step) if n.get("text"))))
    raise RuntimeError(f"Missing UI state {step}: {formatter}")


def tap(node):
    bounds = re.fullmatch(r"\[(\d+),(\d+)\]\[(\d+),(\d+)\]", node.get("bounds", ""))
    if bounds is None:
        raise RuntimeError("UI control has no touch bounds")
    x1, y1, x2, y2 = map(int, bounds.groups())
    if x1 >= x2 or y1 >= y2:
        raise RuntimeError("UI control is not visible")
    adb("shell", "input", "tap", str((x1+x2)//2), str((y1+y2)//2))


def open_picker(step):
    ready = wait_node(f"{step}-trigger", exact("NEXUS_PICK_JSON", APP))
    tap(ready)
    return wait_node(f"{step}-native", documents)


def document_row(root, filename):
    # The label in the Android 11 dialog is a non-actionable TextView.
    # Resolve its enabled DocumentsUI item root, never the Preview control.
    for row in root.iter("node"):
        if (documents(row) and row.get("enabled") == "true"
                and row.get("resource-id") == row.get("package") + ":id/item_root"
                and any(n.get("resource-id") == "android:id/title" and n.get("text") == filename
                        for n in row.iter("node"))):
            return row
    raise RuntimeError(f"No native selectable row for {filename}")


def root_title(root, title):
    for bar in root.iter("node"):
        if (documents(bar) and bar.get("resource-id") == bar.get("package") + ":id/toolbar"
                and any(n.get("text", "").casefold() == title.casefold()
                        for n in bar.iter("node"))):
            return bar
    return None


def list_view_toggle(n):
    return (documents(n) and n.get("resource-id") == n.get("package") + ":id/sub_menu_list"
            and n.get("enabled") == "true" and n.get("clickable") == "true")


def select(step, filename, result):
    open_picker(step)
    # Use the real local Downloads provider instead of the aggregate Recent
    # list. On API 30 the Recent list kept the dialog open despite row taps.
    if root_title(hierarchy(f"{step}-root-before"), "Downloads") is None:
        drawer = wait_node(f"{step}-drawer", lambda n: documents(n)
                           and n.get("content-desc") in ("Show roots", "Open navigation drawer"), 10)
        tap(drawer)
        tap(wait_node(f"{step}-downloads", lambda n: documents(n)
                      and n.get("text", "").casefold() == "downloads"))
    wait_node(f"{step}-file", lambda n: documents(n) and n.get("text") == filename)
    if root_title(hierarchy(f"{step}-root-final"), "Downloads") is None:
        raise RuntimeError("The Android picker is not at the Downloads root")
    # The observed Downloads grid row has no click action and a preview
    # subcontrol. Deliberately use the native list layout instead.
    downloads = hierarchy(f"{step}-display-before")
    toggle = next((n for n in downloads.iter("node") if list_view_toggle(n)), None)
    if toggle is not None:
        tap(toggle)
    wait_node(f"{step}-list", lambda n: documents(n)
              and n.get("resource-id") == n.get("package") + ":id/sub_menu_grid", 12)
    listed = hierarchy(f"{step}-row")
    row = document_row(listed, filename)
    # Verify an ordinary, fully visible wide row before tapping its center.
    points = [int(x) for x in re.findall(r"\d+", row.get("bounds", ""))]
    if len(points) != 4 or points[2] - points[0] < 2 * (points[3] - points[1]):
        raise RuntimeError("The Android picker did not switch to full-width list rows")
    print(f"Native Downloads list row {step}: {row.get('bounds')}", flush=True)
    (EVIDENCE / f"{step}-before-tap.png").write_bytes(adb("exec-out", "screencap", "-p"))
    tap(row)
    try:
        wait_node(f"{step}-result", exact(result, APP))
    except RuntimeError:
        (EVIDENCE / f"{step}-after-tap.png").write_bytes(adb("exec-out", "screencap", "-p"))
        (EVIDENCE / f"{step}-documents.log").write_bytes(
            adb("logcat", "-d", "-t", "400", "DocumentsUI:V", "ActivityTaskManager:I",
                "chromium:W", "*:S"))
        (EVIDENCE / f"{step}-activities.txt").write_bytes(
            adb("shell", "dumpsys", "activity", "activities"))
        raise


def setup():
    field = wait_node("server-form", lambda n: n.get("package") == APP
                      and n.get("class") == "android.widget.EditText")
    tap(field)
    adb("shell", "input", "text", "https://127.0.0.1:19443")
    tap(wait_node("server-submit", server_submit))
    wait_node("tls-content", exact("PICKER_READY", APP))


def picker():
    select("match", "proof-match.json", "PICKER_MATCH")
    select("mismatch", "proof-mismatch.json", "PICKER_MISMATCH")
    open_picker("cancel")
    adb("shell", "input", "keyevent", "4")
    wait_node("cancel-result-unchanged", exact("PICKER_MISMATCH", APP))


if __name__ == "__main__":
    if len(sys.argv) != 3 or sys.argv[2] not in ("--setup-only", "--picker-only"):
        raise SystemExit("choose one isolated UI stage")
    (setup if sys.argv[2] == "--setup-only" else picker)()
