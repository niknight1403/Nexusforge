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


def xml(step):
    remote = "/sdcard/nexus-picker-probe.xml"
    adb("shell", "uiautomator", "dump", remote)
    data = adb("exec-out", "cat", remote)
    (EVIDENCE / f"{step}.xml").write_bytes(data)
    return list(ET.fromstring(data).iter("node"))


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


def select(step, filename, result):
    open_picker(step)
    # A previous choice may already have selected Downloads. Otherwise choose it
    # from the real DocumentsUI root drawer, not via a mocked Activity result.
    try:
        row = wait_node(f"{step}-recent", lambda n: documents(n) and n.get("text") == filename, 6)
    except RuntimeError:
        drawer = wait_node(f"{step}-drawer", lambda n: documents(n)
                           and n.get("content-desc") in ("Show roots", "Open navigation drawer"), 10)
        tap(drawer)
        tap(wait_node(f"{step}-downloads", lambda n: documents(n) and n.get("text") == "Downloads"))
        row = wait_node(f"{step}-file", lambda n: documents(n) and n.get("text") == filename)
    tap(row)
    wait_node(f"{step}-result", exact(result, APP))


def main():
    field = wait_node("server-form", lambda n: n.get("package") == APP
                      and n.get("class") == "android.widget.EditText")
    tap(field)
    adb("shell", "input", "text", "https://127.0.0.1:19443")
    tap(wait_node("server-submit", server_submit))
    wait_node("tls-content", exact("PICKER_READY", APP))
    select("match", "proof-match.json", "PICKER_MATCH")
    select("mismatch", "proof-mismatch.json", "PICKER_MISMATCH")
    open_picker("cancel")
    adb("shell", "input", "keyevent", "4")
    wait_node("cancel-result-unchanged", exact("PICKER_MISMATCH", APP))


if __name__ == "__main__":
    main()
