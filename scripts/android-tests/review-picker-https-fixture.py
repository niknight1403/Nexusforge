"""Loopback-only HTTPS diagnostic for the Android JSON system picker.

Use a disposable emulator and an ephemeral certificate for 127.0.0.1.
This verifies native transport of selected bytes, not the DOT review schema.
"""
import argparse
from hashlib import sha256
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path
import ssl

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


class Fixture(BaseHTTPRequestHandler):
    def do_GET(self):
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
        self.send_header("Content-Security-Policy",
                         "default-src 'none'; script-src 'self'; base-uri 'none'; form-action 'none'")
        self.end_headers()
        self.wfile.write(body)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--cert", required=True)
    parser.add_argument("--key", required=True)
    parser.add_argument("--seed-directory", type=Path, required=True)
    parser.add_argument("--port", type=int, default=0)
    args = parser.parse_args()
    # Must be a fresh private caller-selected directory, never overwrite a file.
    args.seed_directory.mkdir(mode=0o700, exist_ok=False)
    (args.seed_directory / "proof-match.json").write_bytes(PAYLOAD)
    (args.seed_directory / "proof-mismatch.json").write_bytes(b'{"probe":"different"}\n')
    context = ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
    context.minimum_version = ssl.TLSVersion.TLSv1_2
    context.load_cert_chain(args.cert, args.key)
    with HTTPServer(("127.0.0.1", args.port), Fixture) as server:
        server.socket = context.wrap_socket(server.socket, server_side=True)
        print(f"https://127.0.0.1:{server.server_port}", flush=True)
        server.serve_forever()


if __name__ == "__main__":
    main()
