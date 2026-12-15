"""Verify the actual Tk controls with a successful and a cancelled Docker replay."""
import hashlib
import importlib.util
import json
import os
import pathlib
import subprocess
import sys
import time
import tkinter as tk

mode, source, request, tool, image, scratch, receipt = sys.argv[1:]
assert mode in ('stop', 'complete')
scratch, receipt = pathlib.Path(scratch), pathlib.Path(receipt)
os.environ["TMPDIR"] = str(scratch)
spec = importlib.util.spec_from_file_location(
    "dot_replay_desktop", pathlib.Path(__file__).with_name("dot-replay-desktop.py")
)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)
wrapper = pathlib.Path(__file__).resolve().with_name("dot-replay-portfolio.sh")
replay = module.Replay(
    ["/bin/bash", str(wrapper), "--run-local-portfolio-replay", source, "--request",
     request, tool, image, str(receipt)], receipt
)


def docker(*args):
    return subprocess.check_output(["docker", *args], text=True, timeout=5).splitlines()


def tick_until(condition, seconds):
    end = time.monotonic() + seconds
    while time.monotonic() < end:
        root.update()
        if condition():
            return
        time.sleep(0.08)
    raise AssertionError(f"Timed out while desktop was {replay.state}")


container = None


def owned_running_container():
    global container
    for name in docker("ps", "--filter", "name=nexus-go-", "--format", "{{.Names}}"):
        for host in docker("inspect", "--format",
                           '{{range .Mounts}}{{if eq .Destination "/work"}}{{println .Source}}{{end}}{{end}}', name):
            mount = pathlib.Path(host)
            if mount.name == "stage" and scratch in mount.parents:
                container = name
                return True
    assert replay.state == "running", replay.state
    return False


root = tk.Tk()
start, stop, digest_entry = module.install_controls(root, replay)
try:
    root.update()
    assert start.winfo_ismapped() and stop.winfo_ismapped()
    assert replay.proc is None and stop.instate(["disabled"])
    start.invoke()
    tick_until(owned_running_container, 25)
    assert start.instate(["disabled"]) and stop.instate(["!disabled"])
    if mode == "stop":
        stop.invoke()
        assert replay.state == "stopping"
        tick_until(lambda: replay.state == "stopped", 30)
        assert replay.proc.returncode == 143
        assert not receipt.exists() and replay.digest is None and not digest_entry.get()
    else:
        tick_until(lambda: replay.state not in ("running", "stopping"), 220)
        assert replay.state == "passed" and replay.proc.returncode == 0
        data = receipt.read_bytes()
        expected_digest = hashlib.sha256(data).hexdigest()
        assert digest_entry.winfo_ismapped() and digest_entry.instate(["readonly"])
        assert digest_entry.get() == expected_digest == replay.digest
        evidence = json.loads(data)
        assert evidence["revision"] == json.loads(pathlib.Path(request).read_bytes())["revision"]
        assert evidence["source_repository"] == "niknight1403/Nexusforge"
        assert evidence["tested_package"] == "./internal/portfolio"
        assert evidence["tests_executed"] and evidence["baseline_nonzero"]
        assert evidence["network"] == "none" and evidence["publish_allowed"] is False
        assert evidence["source_checkout_unchanged"] is True
    assert container not in docker("ps", "-a", "--format", "{{.Names}}")
    assert not list(scratch.iterdir())
    subprocess.run(["git", "-C", source, "diff", "--exit-code"], check=True, timeout=5)
    if mode == "stop":
        print("PASS real Tk Start/Stop cancelled the actual Docker child with no receipt or workspace.")
    else:
        print("PASS real Tk Start completed the actual offline replay and displayed the independent receipt SHA-256.")
finally:
    if replay.proc is not None and replay.proc.poll() is None:
        replay.proc.terminate()
        replay.proc.wait(timeout=45)
    root.destroy()
