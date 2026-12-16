"""Loopback-only HTTPS diagnostic for the Android JSON system picker.

Use a disposable emulator and an ephemeral certificate for 127.0.0.1.
This verifies native transport of selected bytes, not the DOT review schema.
"""
import argparse
from base64 import b64encode
from hashlib import sha256
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
import ssl
import json
import re

PAYLOAD = b'{"probe":"nexus-picker","version":1}\n'
EXPECTED = sha256(PAYLOAD).hexdigest()
HTML = """<!doctype html>
<html lang="en"><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>NexusForge picker smoke</title>
<h1>NexusForge picker smoke</h1>
<label for="file">NEXUS_PICK_JSON</label>
<input type="file" id="file" accept=".json,application/json" aria-label="Select JSON evidence">
<p role="status" id="result">PICKER_READY</p>
<script src="/picker.js"></script></html>
"""
JS = """
const file = document.getElementById('file');
const result = document.getElementById('result');
file.addEventListener('change', async () => {
    try {
        if (file.files.length !== 1 || file.files[0].size > 16384) {
            result.textContent = 'PICKER_REJECTED';
            return;
        }
        const data = await file.files[0].arrayBuffer();
        const digest = Array.from(new Uint8Array(await crypto.subtle.digest('SHA-256', data)),
                                  b => b.toString(16).padStart(2, '0')).join('');
        result.textContent = digest === '__EXPECTED__' ? 'PICKER_MATCH' : 'PICKER_MISMATCH';
    } catch {
        result.textContent = 'PICKER_READ_FAILED';
    } finally {
        file.value = '';
    }
});
""".replace("__EXPECTED__", EXPECTED)
ROUTES = {"/": ("text/html; charset=utf-8", HTML),
          "/picker.js": ("text/javascript; charset=utf-8", JS)}


REPOSITORY = "niknight1403/Nexusforge"
REVISION = "a" * 40


class Fixture(BaseHTTPRequestHandler):
    def send_json(self, status, value):
        body = json.dumps(value).encode("utf-8")
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.end_headers()
        self.wfile.write(body)

    def authorized(self):
        return self.headers.get("X-NexusForge-Token") == "android-dot-fixture"

    def do_POST(self):
        if self.path != "/api/dot/workspace" or not self.authorized():
            self.send_json(404, {"error": "fixture route unavailable"})
            return
        try:
            size = int(self.headers.get("Content-Length", "0"))
            if not 0 < size <= 1024:
                raise ValueError()
            request = json.loads(self.rfile.read(size))
            if request != {"repositories": [REPOSITORY]}:
                raise ValueError()
        except (ValueError, TypeError):
            self.send_json(400, {"error": "wrong fixture request"})
            return
        self.send_json(200, {"mode": "read-only-snapshot", "repositories": [{
            "repository": REPOSITORY, "revision": REVISION, "default_branch": "main",
            "files": [{"path": "go.mod", "size": 42}], "suggestions": [],
        }]})

    def do_GET(self):
        if self.path.split("?", 1)[0] == "/api/dot/portfolio" and self.authorized():
            self.send_json(200, {"scope": "accessible", "total": 1, "next_offset": None,
                "repositories": [{"name": REPOSITORY, "category": "Active-Core", "visibility": "public",
                                  "revision": REVISION, "detail_status": "verified", "signals": []}]})
            return
        route = ROUTES.get(self.path)
        if route is None:
            self.send_error(404)
            return
        kind, data = route
        body = data.encode("utf-8")
        self.send_response(200)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Length", str(len(body)))
        self.send_header("Cache-Control", "no-store")
        self.send_header("X-Content-Type-Options", "nosniff")
        csp = "default-src 'none'; script-src 'self'; base-uri 'none'; form-action 'none'"
        if self.path == "/dot-fixture":
            csp = ("default-src 'none'; script-src '" + self.server.dot_script_hash +
                   "'; connect-src 'self'; style-src 'unsafe-inline'; img-src 'self' data:; "
                   "base-uri 'none'; form-action 'none'")
        self.send_header("Content-Security-Policy", csp)
        self.end_headers()
        self.wfile.write(body)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cert", required=True)
    parser.add_argument("--key", required=True)
    parser.add_argument("--seed-directory", type=Path, required=True)
    parser.add_argument("--port", type=int, default=0)
    parser.add_argument("--ui-root", type=Path, required=True)
    args = parser.parse_args()
    # Must be a fresh private caller-selected directory, never overwrite a file.
    args.seed_directory.mkdir(mode=0o700, exist_ok=False)
    (args.seed_directory / "proof-match.json").write_bytes(PAYLOAD)
    (args.seed_directory / "proof-mismatch.json").write_bytes(b'{"probe":"different"}\n')
    source = (args.ui_root / "ui.go").read_text(encoding="utf-8")
    page = re.search(r"const indexHTML = `([\s\S]*)`\s*$", source)[1]
    page = page.replace("/* ATLAS_STYLE */", (args.ui_root / "ui/atlas.css").read_text(encoding="utf-8"))
    page = page.replace("<!-- ATLAS_ART -->", (args.ui_root / "ui/atlas.svg").read_text(encoding="utf-8"))
    script = re.search(r"<script>([\s\S]+?)</script>", page)[1]
    dot_hash = "sha256-" + b64encode(sha256(script.encode("utf-8")).digest()).decode("ascii")
    ROUTES["/dot-fixture"] = ("text/html; charset=utf-8", page)
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.minimum_version = ssl.TLSVersion.TLSv1_2
    context.load_cert_chain(args.cert, args.key)
    with HTTPServer(("127.0.0.1", args.port), Fixture) as server:
        server.dot_script_hash = dot_hash
        server.socket = context.wrap_socket(server.socket, server_side=True)
        print(f"https://127.0.0.1:{server.server_port}", flush=True)
        server.serve_forever()


if __name__ == "__main__":
    main()
