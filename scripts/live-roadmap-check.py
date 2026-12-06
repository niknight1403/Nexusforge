#!/usr/bin/env python3
"""Real acceptance against a dedicated NexusForge instance and accessible repos.
Requires a source manifest containing the explicitly selected dependency category.
Writes a real planned task to that instance, but never dispatches an agent.
"""
import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request

def require(name):
    value = os.environ.get(name, "").strip()
    if not value:
        raise RuntimeError("Missing environment variable: " + name)
    return value

def main():
    base = require("NEXUSFORGE_TEST_URL").rstrip("/")
    parsed = urllib.parse.urlsplit(base)
    if parsed.username or parsed.password or parsed.query or parsed.fragment or parsed.path:
        raise RuntimeError("Use a server origin without credentials or path")
    if parsed.scheme != "https" and not (parsed.scheme == "http" and parsed.hostname in ("localhost", "127.0.0.1", "::1")):
        raise RuntimeError("HTTPS required outside loopback")
    token = require("NEXUSFORGE_ACCESS_TOKEN")
    source = require("NEXUSFORGE_TEST_SOURCE")
    target = require("NEXUSFORGE_TEST_TARGET")
    need = require("NEXUSFORGE_TEST_NEED")
    if source.casefold() == target.casefold():
        raise RuntimeError("Source and target must differ")

    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, req, fp, code, msg, headers, newurl):
            return None

    opener = urllib.request.build_opener(NoRedirect())
    def call(path, payload=None):
        data = None if payload is None else json.dumps(payload).encode()
        req = urllib.request.Request(base + path, data=data, headers={
            "X-NexusForge-Token": token, "Content-Type": "application/json"
        })
        with opener.open(req, timeout=45) as res:
            raw = res.read(8 * 1024 * 1024 + 1)
            if len(raw) > 8 * 1024 * 1024:
                raise RuntimeError("Response too large")
            return json.loads(raw)

    def check(condition, message):
        if not condition:
            raise RuntimeError(message)

    # Exercise authentication against the real service before any writes.
    for path in ("/api/ecosystem/repositories", "/api/ecosystem/roadmap"):
        for headers in ({}, {"X-NexusForge-Token": "invalid-acceptance-token"}):
            try:
                with opener.open(urllib.request.Request(base + path, headers=headers), timeout=15):
                    raise RuntimeError("Protected endpoint accepted missing or invalid credentials")
            except urllib.error.HTTPError as exc:
                if exc.code not in (401, 403):
                    raise RuntimeError("Unexpected authentication response: HTTP " + str(exc.code)) from None
    check(call("/healthz").get("status") == "ok", "Health check failed")
    inventory = call("/api/ecosystem/repositories")
    names = {r["full_name"].casefold() for r in inventory["repositories"]}
    check({source.casefold(), target.casefold()} <= names, "Repositories inaccessible")
    result = call("/api/ecosystem/candidates?" + urllib.parse.urlencode({
        "source": source, "target": target, "need": need
    }))
    candidates = result["candidates"]
    check(result.get("manifest_found") and len(candidates) == 1, "No matching manifest evidence")
    candidate = candidates[0]
    revision = candidate["revision"]
    check(len(revision) == 40 and all(c in "0123456789abcdef" for c in revision), "Invalid revision")
    check(candidate["status"] == "investigation-required" and bool(candidate["evidence"]), "Missing evidence")
    payload = {"source": source, "target": target, "need": need, "revision": revision}
    if "--verify-existing" in sys.argv[1:]:
        tasks = call("/api/ecosystem/roadmap")["tasks"]
        matches = [task for task in tasks if task["blueprint"]["source"].casefold() == source.casefold()
                   and task["blueprint"]["target"].casefold() == target.casefold()
                   and task["blueprint"]["revision"] == revision
                   and task["blueprint"]["category"] == need]
        check(len(matches) == 1, "Previously saved task missing or duplicated")
        check(matches[0]["status"] == "planned" and matches[0]["blueprint"]["prompt"] == candidate["prompt"], "Previously saved task differs")
        print("PASS: previously saved task survived restart without recreation")
        return
    first = call("/api/ecosystem/roadmap", payload)
    second = call("/api/ecosystem/roadmap", payload)
    check(first["id"] == second["id"] and first["status"] == "planned", "Idempotency failed")
    listed = call("/api/ecosystem/roadmap")["tasks"]
    matches = [task for task in listed if task["id"] == first["id"]]
    check(len(matches) == 1 and matches[0]["blueprint"]["prompt"] == candidate["prompt"], "Stored prompt mismatch")
    print("PASS: live discovery, pinned manifest, candidate, persistent task, duplicate protection, prompt equality")

if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        # Avoid dumping request headers, response bodies or repository names.
        print("FAIL: " + (str(exc) if isinstance(exc, RuntimeError) else type(exc).__name__), file=sys.stderr)
        sys.exit(1)
