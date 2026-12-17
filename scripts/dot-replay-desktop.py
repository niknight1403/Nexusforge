"""Desktop-only controls for the fixed, authorized NexusForge replay."""
import argparse
import hashlib
import pathlib
import re
import signal
import subprocess
import sys


class Replay:
    def __init__(self, argv, receipt):
        self.argv = tuple(argv)
        self.receipt = receipt
        self.proc = None
        self.state = "ready"
        self.digest = None

    def start(self):
        if self.state != "ready":
            return
        if self.receipt.exists() or self.receipt.is_symlink():
            self.state = "failed"
            return
        try:
            self.proc = subprocess.Popen(
                self.argv, stdin=subprocess.DEVNULL, stdout=subprocess.DEVNULL,
                stderr=subprocess.DEVNULL, start_new_session=True,
            )
        except OSError:
            self.state = "failed"
            return
        self.state = "running"

    def stop(self):
        if self.state != "running":
            return
        self.state = "stopping"
        self.proc.terminate()  # wrapper owns and cleans up its own child and container

    def poll(self):
        if self.state not in ("running", "stopping"):
            return
        rc = self.proc.poll()
        if rc is None:
            return
        if rc == 0:
            try:
                if self.receipt.is_symlink() or not self.receipt.is_file():
                    raise OSError("no regular receipt")
                with self.receipt.open("rb") as stream:
                    data = stream.read(16385)
                if not 0 < len(data) <= 16384:
                    raise OSError("unexpected receipt size")
                self.digest = hashlib.sha256(data).hexdigest()
                self.state = "passed"
                return
            except OSError:
                pass
        if self.state == "stopping" and rc in (130, 143, -signal.SIGTERM) and not (
            self.receipt.exists() or self.receipt.is_symlink()
        ):
            self.state = "stopped"
        else:
            self.state = "failed"


def replay_from_args(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--checkout", required=True, type=pathlib.Path)
    parser.add_argument("--request", required=True, type=pathlib.Path)
    parser.add_argument("--trusted-binary", required=True, type=pathlib.Path)
    parser.add_argument("--local-go-image", required=True)
    parser.add_argument("--new-receipt", required=True, type=pathlib.Path)
    parser.add_argument("--proposal", type=pathlib.Path, help="Local template proposal; no model is started.")
    parser.add_argument("--proposal-sha256", help="Expected SHA-256 from a separate trusted source.")
    args = parser.parse_args(argv)
    if (args.proposal is None) != (args.proposal_sha256 is None):
        parser.error("--proposal and --proposal-sha256 must be supplied together.")
    if args.proposal_sha256 is not None and not re.fullmatch(r"[a-f0-9]{64}", args.proposal_sha256):
        parser.error("Use a full lowercase SHA-256 for the proposal.")
    if not re.fullmatch(r"sha256:[a-f0-9]{64}", args.local_go_image):
        parser.error("Use an existing immutable local image ID.")
    wrapper = pathlib.Path(__file__).resolve().with_name("dot-replay-portfolio.sh")
    receipt = args.new_receipt.absolute()
    command = ["/bin/bash", str(wrapper), "--run-local-portfolio-replay",
               str(args.checkout.absolute()), "--request", str(args.request.absolute()),
               str(args.trusted_binary.absolute()), args.local_go_image, str(receipt)]
    if args.proposal is not None:
        command.extend(("--proposal", str(args.proposal.absolute()), args.proposal_sha256))
    return Replay(command, receipt), args.proposal is not None


def main(argv=None):
    if sys.platform != "linux":
        raise SystemExit("Das lokale Replay-Fenster benötigt einen Linux-Desktop.")
    replay, includes_proposal = replay_from_args(argv)
    try:
        import tkinter as tk
    except ImportError as error:
        raise SystemExit("Tk ist nicht verfügbar.") from error
    try:
        root = tk.Tk()
    except tk.TclError as error:
        raise SystemExit("Der lokale Desktop ist nicht verfügbar.") from error
    install_controls(root, replay, includes_proposal=includes_proposal)
    root.mainloop()


def install_controls(root, replay, *, includes_proposal=False):
    from tkinter import StringVar, ttk

    root.title("NexusForge · Lokaler Replay")
    panel = ttk.Frame(root, padding=20)
    panel.pack(fill="both", expand=True)
    ttk.Label(panel, text="NexusForge · Portfolio-Replay").pack(anchor="w")
    explanation = ("Ausgewählter Vorlagenvorschlag. Prüfung erst nach Start. "
                   "Kein Modellstart, Push oder Upload." if includes_proposal else
                   "Fester Offline-Test. Kein neues Modell, kein Push oder Upload.")
    ttk.Label(panel, text=explanation, wraplength=480).pack(anchor="w", pady=6)
    status = StringVar(master=root)
    result = StringVar(master=root)
    ttk.Label(panel, textvariable=status, wraplength=480).pack(anchor="w", pady=8)
    digest_entry = ttk.Entry(panel, textvariable=result, state="readonly", width=67)
    digest_entry.pack(fill="x")
    buttons = ttk.Frame(panel)
    buttons.pack(anchor="w", pady=8)
    start = ttk.Button(buttons, text="Offline-Test starten", command=replay.start)
    start.pack(side="left")
    stop = ttk.Button(buttons, text="Stoppen", command=replay.stop)
    stop.pack(side="left", padx=8)
    closing = False

    def request_close():
        nonlocal closing
        closing = True
        replay.stop()

    root.protocol("WM_DELETE_WINDOW", request_close)
    signal.signal(signal.SIGTERM, lambda *_: request_close())
    signal.signal(signal.SIGINT, lambda *_: request_close())
    messages = {
        "ready": "Bereit. Der Test startet erst nach Bestätigung.",
        "running": "Der lokale Replay-Prozess läuft.",
        "stopping": "Stopp angefordert. Warte auf die lokale Bereinigung.",
        "stopped": "Gestoppt. Kein Ergebnisbeleg geschrieben.",
        "passed": "Offline-Test bestanden. SHA-256 des Ergebnisbelegs:",
        "failed": "Nicht bestätigt. Prüfe Auftragsdatei, exakte Git-Revision und lokalen Runner.",
    }

    def tick():
        replay.poll()
        status.set(messages[replay.state])
        if replay.digest:
            result.set(replay.digest)
        start.configure(state="normal" if replay.state == "ready" and not closing else "disabled")
        stop.configure(state="normal" if replay.state == "running" else "disabled")
        if closing and replay.state not in ("running", "stopping"):
            root.destroy()
        else:
            root.after(100, tick)

    tick()
    return start, stop, digest_entry


if __name__ == "__main__":
    main()
