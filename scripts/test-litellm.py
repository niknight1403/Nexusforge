#!/usr/bin/env python3
"""Verify cost policy and exercise the real pinned proxy against loopback fixtures."""
import argparse
import importlib.metadata
import importlib.util
import json
import os
from pathlib import Path
import secrets
import socket
import subprocess
import sys
import tempfile
import threading
import time
import unittest
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import urllib.error
import urllib.request

import yaml

root = Path(__file__).resolve().parents[1]
source = root / "config/litellm"
spec = importlib.util.spec_from_file_location("gateway_policy", source / "entrypoint.py")
policy_module = importlib.util.module_from_spec(spec)
assert spec.loader
spec.loader.exec_module(policy_module)
policy = yaml.safe_load((source / "config.yaml").read_text())
key = "sk-" + secrets.token_hex(32)
pinned = "1.112.3"
real_proxy = None


class PolicyTest(unittest.TestCase):
    def config(self, **env):
        return policy_module.compile_config(policy, {"LITELLM_MASTER_KEY": key, **env})

    def test_cloud_keys_do_not_opt_in(self):
        rendered = self.config(GROQ_API_KEY="fixture-value", OPENROUTER_API_KEY="fixture-value")
        self.assertEqual(len(rendered["model_list"]), 4)
        self.assertEqual(rendered["router_settings"]["fallbacks"], [])
        self.assertTrue(all(x["litellm_params"]["model"] == "ollama_chat/llama3.2" for x in rendered["model_list"]))
        self.assertNotIn(key, yaml.safe_dump(rendered))

    def test_partial_provider_chain_and_secret_references(self):
        rendered = self.config(NEXUSFORGE_ALLOW_REMOTE_LLM="true", GROQ_API_KEY="fixture-value")
        self.assertEqual(rendered["router_settings"]["fallbacks"][0], {"fast-free": ["local-fallback"]})
        self.assertEqual(len(rendered["model_list"]), 4)
        self.assertIn("os.environ/GROQ_API_KEY", yaml.safe_dump(rendered))
        self.assertNotIn("fixture-value", yaml.safe_dump(rendered))
        self.assertNotIn("gemini/", yaml.safe_dump(rendered))

    def test_order_and_bounded_settings(self):
        rendered = self.config(NEXUSFORGE_ALLOW_REMOTE_LLM="true", GROQ_API_KEY="fixture",
                               GEMINI_API_KEY="fixture", OPENROUTER_API_KEY="fixture")
        self.assertEqual(rendered["router_settings"]["fallbacks"], [
            {"fast-free": ["upstream-groq", "upstream-gemini", "local-fallback"]},
            {"coder-default": ["upstream-openrouter", "upstream-gemini", "local-fallback"]},
            {"reasoning-default": ["upstream-openrouter", "upstream-groq", "local-fallback"]},
        ])
        self.assertEqual(rendered["router_settings"]["cooldown_time"], 60)
        self.assertEqual(rendered["router_settings"]["num_retries"], 0)

    def test_invalid_key_origin_and_model_rejected(self):
        for env in [
            {"LITELLM_MASTER_KEY": "short"},
            {"OLLAMA_BASE_URL": "http://example.test:11434"},
            {"OLLAMA_BASE_URL": "https://example.test"},
            {"OLLAMA_BASE_URL": "http://ollama:11434/api"},
            {"OLLAMA_BASE_URL": "http://u:p@ollama:11434"},
            {"OLLAMA_MODEL": "https://bad model"},
        ]:
            with self.subTest(field=next(iter(env))), self.assertRaises(ValueError):
                self.config(**env)

    def test_real_proxy(self):
        if not real_proxy:
            self.skipTest("run with --live to exercise the pinned local CLI")
        self.assertEqual(importlib.metadata.version("litellm"), pinned)
        events = []
        upstream_key = "sk-" + secrets.token_hex(32)

        class Fixture(BaseHTTPRequestHandler):
            def log_message(self, *_):
                pass

            def do_POST(self):
                data = json.loads(self.rfile.read(int(self.headers["Content-Length"])))
                events.append((self.path, data.get("model")))
                if self.path == "/api/chat":
                    payload = {"model": "llama3.2", "created_at": "2026-01-01T00:00:00Z",
                               "message": {"role": "assistant", "content": "loopback-ollama"},
                               "done": True, "done_reason": "stop", "eval_count": 3, "prompt_eval_count": 3}
                    code = 200
                else:
                    code = 429
                    payload = {"error": {"message": "fixture quota", "type": "rate_limit_error", "code": "rate_limit_exceeded"}}
                body = json.dumps(payload).encode()
                self.send_response(code)
                self.send_header("Content-Type", "application/json")
                self.send_header("Content-Length", str(len(body)))
                self.end_headers()
                self.wfile.write(body)

        fixture = ThreadingHTTPServer(("127.0.0.1", 0), Fixture)
        thread = threading.Thread(target=fixture.serve_forever, daemon=True)
        thread.start()
        self.addCleanup(fixture.server_close)
        self.addCleanup(fixture.shutdown)
        target = f"http://127.0.0.1:{fixture.server_port}"
        self.assertEqual(self.config(OLLAMA_BASE_URL=target)["router_settings"]["fallbacks"], [])
        rendered = self.config(OLLAMA_BASE_URL=target, NEXUSFORGE_ALLOW_REMOTE_LLM="true",
                               OPENROUTER_API_KEY=upstream_key, GROQ_API_KEY=upstream_key, GEMINI_API_KEY=upstream_key)
        self.assertEqual(rendered["router_settings"]["fallbacks"][0],
                         {"fast-free": ["upstream-groq", "upstream-gemini", "local-fallback"]})
        # Replace the registered remote transport with a local 429 fixture. The
        # model aliases, generated fallback configuration and proxy remain real.
        for item in rendered["model_list"]:
            params = item["litellm_params"]
            if "api_key" in params:
                vendor = params["model"].split("/", 1)[0]
                params.update(model="openai/gpt-4o-mini", api_base=f"{target}/{vendor}/v1")

        with tempfile.TemporaryDirectory() as work:
            conf = Path(work) / "effective.yaml"
            conf.write_text(yaml.safe_dump(rendered))
            with socket.socket() as reservation:
                reservation.bind(("127.0.0.1", 0))
                port = reservation.getsockname()[1]
            env = {"PATH": os.environ["PATH"], "HOME": work, "TMPDIR": work,
                   "LITELLM_MASTER_KEY": key, "OPENROUTER_API_KEY": upstream_key,
                   "GROQ_API_KEY": upstream_key, "GEMINI_API_KEY": upstream_key,
                   "LITELLM_LOCAL_MODEL_COST_MAP": "True", "LITELLM_TELEMETRY": "False",
                   "DO_NOT_TRACK": "1"}
            with (Path(work) / "proxy.log").open("wb") as log:
                proc = subprocess.Popen([real_proxy, "--config", str(conf), "--host", "127.0.0.1",
                                         "--port", str(port)], env=env, stdout=log, stderr=log)
                try:
                    origin = f"http://127.0.0.1:{port}"
                    for _ in range(120):
                        try:
                            with urllib.request.urlopen(origin + "/health/liveliness", timeout=1) as response:
                                self.assertEqual(response.status, 200)
                            break
                        except OSError:
                            if proc.poll() is not None:
                                self.fail("real LiteLLM process exited during config startup")
                            time.sleep(0.25)
                    else:
                        self.fail("real LiteLLM process did not become ready")
                    with self.assertRaises(urllib.error.HTTPError) as denied:
                        urllib.request.urlopen(origin + "/v1/models", timeout=5)
                    self.assertIn(denied.exception.code, (401, 403))
                    req = urllib.request.Request(origin + "/v1/models", headers={"Authorization": "Bearer " + key})
                    with urllib.request.urlopen(req, timeout=5) as response:
                        ids = {x["id"] for x in json.load(response)["data"]}
                    self.assertTrue(set(policy["nexusforge"]["aliases"]) <= ids)
                    body = json.dumps({"model": "fast-free", "messages": [
                        {"role": "user", "content": "local fixture"}], "max_tokens": 16}).encode()
                    req = urllib.request.Request(origin + "/v1/chat/completions", data=body,
                        headers={"Authorization": "Bearer " + key, "Content-Type": "application/json"})
                    with urllib.request.urlopen(req, timeout=20) as response:
                        self.assertEqual(json.load(response)["choices"][0]["message"]["content"], "loopback-ollama")
                    self.assertEqual(events, [(f"/{vendor}/v1/chat/completions", "gpt-4o-mini")
                                              for vendor in ("openrouter", "groq", "gemini")]
                                     + [("/api/chat", "llama3.2")])
                finally:
                    proc.terminate()
                    try:
                        proc.wait(timeout=10)
                    except subprocess.TimeoutExpired:
                        proc.kill()
                        proc.wait(timeout=5)


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("--live", metavar="LITELLM_EXE")
    args = parser.parse_args()
    real_proxy = args.live
    unittest.main(argv=[sys.argv[0]], verbosity=2)
