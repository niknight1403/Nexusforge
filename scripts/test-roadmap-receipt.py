#!/usr/bin/env python3
"""Exercise the acceptance CLI against a disposable loopback HTTP fixture."""
import copy
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
from pathlib import Path
import stat
import subprocess
import sys
import tempfile
import threading
import unittest

SCRIPT = Path(__file__).with_name("live-roadmap-check.py")
TOKEN = "fixture-only-session-token"
BLUEPRINT = {
    "source": "fixture/quelle", "target": "fixture/ziel", "category": "event-stream-queue",
    "revision": "a" * 40, "status": "investigation-required",
    "prompt": "Externe Integration nur prüfen: 🔍", "evidence": [{"path": "package.json"}],
}
TASK = {"id": "b" * 64, "status": "planned", "created_at": "2026-01-01T00:00:00Z",
        "blueprint": BLUEPRINT}


class ReceiptTest(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        self.receipt = Path(self.temp.name) / "receipt.json"
        self.tasks = [copy.deepcopy(TASK)]
        self.single_task = copy.deepcopy(TASK)
        self.list_unavailable = False
        self.calls = []
        test = self

        class Handler(BaseHTTPRequestHandler):
            def log_message(self, *_):
                pass

            def respond(self):
                path = self.path.split("?", 1)[0]
                authorized = self.headers.get("X-NexusForge-Token") == TOKEN
                test.calls.append((self.command, path, authorized))
                status = 200
                payload = {}
                if not authorized:
                    status = 401
                elif self.command == "POST":
                    self.rfile.read(int(self.headers["Content-Length"]))
                    payload = TASK
                elif path == "/healthz":
                    payload = {"status": "ok"}
                elif path == "/api/ecosystem/repositories":
                    payload = {"repositories": [{"full_name": BLUEPRINT[k]} for k in ("source", "target")]}
                elif path == "/api/ecosystem/candidates":
                    payload = {"manifest_found": True, "candidates": [BLUEPRINT]}
                elif path == "/api/ecosystem/roadmap":
                    payload = {"tasks": test.tasks}
                    status = 503 if test.list_unavailable else 200
                elif path == "/api/ecosystem/roadmap/" + TASK["id"]:
                    payload = test.single_task
                    status = 404 if payload is None else 200
                else:
                    status = 404
                body = json.dumps(payload).encode()
                self.send_response(status)
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

            do_GET = respond
            do_POST = respond

        self.server = ThreadingHTTPServer(("127.0.0.1", 0), Handler)
        self.addCleanup(self.server.server_close)
        self.thread = threading.Thread(target=self.server.serve_forever)
        self.thread.start()
        self.addCleanup(self.thread.join)
        self.addCleanup(self.server.shutdown)

    def cli(self, mode, accepted=False):
        env = {"NEXUSFORGE_TEST_URL": f"http://127.0.0.1:{self.server.server_port}",
               "NEXUSFORGE_ACCESS_TOKEN": TOKEN}
        if accepted:
            env.update(NEXUSFORGE_TEST_SOURCE=BLUEPRINT["source"],
                       NEXUSFORGE_TEST_TARGET=BLUEPRINT["target"],
                       NEXUSFORGE_TEST_NEED=BLUEPRINT["category"])
        return subprocess.run([sys.executable, str(SCRIPT), mode, str(self.receipt)],
                              env=env, capture_output=True, text=True, timeout=6)

    def record(self):
        result = self.cli("--write-receipt", accepted=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(stat.S_IMODE(self.receipt.stat().st_mode), 0o600)
        self.assertEqual(set(json.loads(self.receipt.read_text())), {"version", "id", "sha256"})
        self.assertEqual(sum(call[0] == "POST" for call in self.calls), 2)
        self.calls.clear()

    def verify(self, code):
        result = self.cli("--verify-receipt")
        self.assertEqual(result.returncode, code, result.stderr)
        self.assertEqual(self.calls, [("GET", "/api/ecosystem/roadmap/" + TASK["id"], True)])
        self.calls.clear()

    def test_round_trip_accepts_reordered_keys_without_rediscovery(self):
        self.record()
        self.single_task = dict(reversed(list(TASK.items())))
        self.list_unavailable = True
        self.verify(0)

    def test_same_id_with_changed_content_is_rejected(self):
        self.record()
        for field in ("created_at", "status", "nested_evidence"):
            with self.subTest(field=field):
                changed = copy.deepcopy(TASK)
                if field == "nested_evidence":
                    changed["blueprint"]["evidence"].clear()
                else:
                    changed[field] = "changed"
                self.single_task = changed
                self.verify(1)

    def test_missing_and_wrong_id_are_rejected(self):
        self.record()
        for value in (None, {**TASK, "id": "c" * 64}):
            self.single_task = value
            self.verify(1)

    def test_missing_malformed_and_oversized_receipt_stop_before_network(self):
        self.assertEqual(self.cli("--verify-receipt").returncode, 1)
        for raw in ("{", '{"version":true}', " " * 513):
            self.receipt.write_text(raw)
            self.assertEqual(self.cli("--verify-receipt").returncode, 1)
        self.assertEqual(self.calls, [])


if __name__ == "__main__":
    unittest.main()
