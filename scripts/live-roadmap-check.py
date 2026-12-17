#!/usr/bin/env python3
"""Real acceptance against a dedicated NexusForge instance and accessible repos.
Requires a source manifest containing the explicitly selected dependency category.
Writes a real planned task to that instance, but never dispatches an agent.
"""
import argparse
import hashlib
import json
import os
import re
import sys
import urllib.error
import urllib.parse
import urllib.request

def require(name):
    value = os.environ.get(name, "").strip()
    if not value:
        raise RuntimeError("Missing environment variable: " + name)
    return value

def check(condition, message):
    if not condition:
        raise RuntimeError(message)

def task_receipt(task):
    task_id = task.get("id")
    check(isinstance(task_id, str) and re.fullmatch(r"[a-f0-9]{64}", task_id), "Invalid task ID")
    check(task.get("status") == "planned" and bool(task.get("created_at")), "Invalid task state")
    canonical = json.dumps(task, sort_keys=True, separators=(",", ":"), ensure_ascii=True, allow_nan=False)
    return {"version": 1, "id": task_id, "sha256": hashlib.sha256(canonical.encode("ascii")).hexdigest()}

def saved_task(call, task_id):
    tasks = call("/api/ecosystem/roadmap")["tasks"]
    matches = [task for task in tasks if task["id"] == task_id]
    check(len(matches) == 1, "Previously saved task missing or duplicated")
    return matches[0]

def read_receipt(path):
    with open(path, encoding="utf-8") as file:
        raw = file.read(513)
    check(len(raw) <= 512, "Oversized receipt")
    receipt = json.loads(raw)
    check(isinstance(receipt, dict) and receipt.keys() == {"version", "id", "sha256"}
          and type(receipt["version"]) is int and receipt["version"] == 1
          and all(isinstance(receipt[k], str) and re.fullmatch(r"[a-f0-9]{64}", receipt[k])
                  for k in ("id", "sha256")), "Invalid receipt")
    return receipt

def main():
    parser = argparse.ArgumentParser(description=__doc__)
    mode = parser.add_mutually_exclusive_group(required=True)
    mode.add_argument("--write-receipt", metavar="PATH")
    mode.add_argument("--verify-receipt", metavar="PATH")
    args = parser.parse_args()
    base = require("NEXUSFORGE_TEST_URL").rstrip("/")
    parsed = urllib.parse.urlsplit(base)
    if parsed.username or parsed.password or parsed.query or parsed.fragment or parsed.path:
        raise RuntimeError("Use a server origin without credentials or path")
    if parsed.scheme != "https" and not (parsed.scheme == "http" and parsed.hostname in ("localhost", "127.0.0.1", "::1")):
        raise RuntimeError("HTTPS required outside loopback")
    expected = os.environ.get("NEXUSFORGE_TEST_EXPECTED_REVISION", "")
    if parsed.scheme == "https" or expected:
        check(re.fullmatch(r"[a-f0-9]{40}", expected), "Expected full deployment revision is required")
    token = require("NEXUSFORGE_ACCESS_TOKEN")

    class NoRedirect(urllib.request.HTTPRedirectHandler):
        def redirect_request(self, req, fp, code, msg, headers, newurl):
            return None

    opener = urllib.request.build_opener(NoRedirect())
    def call(path, payload=None, authenticated=True):
        data = None if payload is None else json.dumps(payload).encode()
        headers = {"Content-Type": "application/json"}
        if authenticated:
            headers["X-NexusForge-Token"] = token
        req = urllib.request.Request(base + path, data=data, headers=headers)
        with opener.open(req, timeout=45) as res:
            raw = res.read(8 * 1024 * 1024 + 1)
            if len(raw) > 8 * 1024 * 1024:
                raise RuntimeError("Response too large")
            return json.loads(raw)

    if args.verify_receipt:
        receipt = read_receipt(args.verify_receipt)

    if expected:
        health = call("/healthz", authenticated=False)
        check(isinstance(health, dict) and health.get("status") == "ok"
              and health.get("deployment_revision") == expected,
              "Health check did not confirm the expected deployment revision")

    if args.verify_receipt:
        # Probe only the receipt's exact task, not inventory or unrelated stored plans.
        # read_receipt has already restricted the ID to 64 lowercase hex characters.
        task = call("/api/ecosystem/roadmap/" + receipt["id"])
        check(isinstance(task, dict) and task_receipt(task) == receipt, "Previously saved task differs")
        print("PASS: persisted task matches the pre-replacement receipt without rediscovery or recreation")
        return

    source = require("NEXUSFORGE_TEST_SOURCE")
    target = require("NEXUSFORGE_TEST_TARGET")
    need = require("NEXUSFORGE_TEST_NEED")
    check(source.casefold() != target.casefold(), "Source and target must differ")

    # Exercise authentication against the real service before any writes.
    for path in ("/api/ecosystem/repositories", "/api/ecosystem/roadmap"):
        for headers in ({}, {"X-NexusForge-Token": "invalid-acceptance-token"}):
            try:
                with opener.open(urllib.request.Request(base + path, headers=headers), timeout=15):
                    raise RuntimeError("Protected endpoint accepted missing or invalid credentials")
            except urllib.error.HTTPError as exc:
                if exc.code not in (401, 403):
                    raise RuntimeError("Unexpected authentication response: HTTP " + str(exc.code)) from None
    if not expected:
        check(call("/healthz", authenticated=False).get("status") == "ok", "Health check failed")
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
    first = call("/api/ecosystem/roadmap", payload)
    second = call("/api/ecosystem/roadmap", payload)
    receipt = task_receipt(first)
    check(task_receipt(second) == receipt, "Idempotency failed")
    listed = saved_task(call, receipt["id"])
    check(listed["blueprint"] == candidate and task_receipt(listed) == receipt, "Stored task mismatch")
    with open(args.write_receipt, "x", encoding="utf-8",
              opener=lambda path, flags: os.open(path, flags, 0o600)) as file:
        json.dump(receipt, file, sort_keys=True)
    print("PASS: live discovery, pinned manifest, persistent task, duplicate protection and private receipt")

if __name__ == "__main__":
    try:
        main()
    except Exception as exc:
        # Avoid dumping request headers, response bodies or repository names.
        print("FAIL: " + (str(exc) if isinstance(exc, RuntimeError) else type(exc).__name__), file=sys.stderr)
        sys.exit(1)
