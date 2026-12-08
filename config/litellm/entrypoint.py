"""Compile the project routing policy and launch the pinned LiteLLM proxy."""
import copy
import os
import re
import sys
import tempfile
from pathlib import Path
from urllib.parse import urlsplit

import yaml


def model(env, name, default):
    value = env.get(name) or default
    if not re.fullmatch(r"[A-Za-z0-9._:/-]{1,160}", value):
        raise ValueError(f"{name} has an invalid model identifier")
    return value


def compile_config(policy, env):
    """Emit environment references only. Missing provider keys cannot create routes."""
    key = env.get("LITELLM_MASTER_KEY", "")
    if not re.fullmatch(r"[A-Za-z0-9_-]{32,160}", key):
        raise ValueError("LITELLM_MASTER_KEY must be a dedicated random key (at least 32 characters)")
    allow_remote = env.get("NEXUSFORGE_ALLOW_REMOTE_LLM") == "true"
    ollama_url = env.get("OLLAMA_BASE_URL") or "http://ollama:11434"
    try:
        base = urlsplit(ollama_url)
        if (
            not base.hostname or base.username is not None or base.password is not None
            or base.query or base.fragment or base.path not in ("", "/")
            or any(ord(char) <= 32 or ord(char) >= 127 for char in ollama_url)
            or not re.fullmatch(r"[A-Za-z0-9.:-]+", base.hostname)
            or (base.port is not None and not 1 <= base.port <= 65535)
            or not (
                base.scheme == "http" and base.hostname in (
                    "ollama", "localhost", "127.0.0.1", "::1"
                )
                or base.scheme == "https" and allow_remote
            )
        ):
            raise ValueError
    except ValueError:
        raise ValueError("OLLAMA_BASE_URL must be an approved local HTTP host or opt-in HTTPS origin") from None

    routes = {
        "local-fallback": {
            "model": "ollama_chat/" + model(env, "OLLAMA_MODEL", "llama3.2"),
            "api_base": ollama_url.rstrip("/"),
            "timeout": 22,
        }
    }
    settings = copy.deepcopy({k: v for k, v in policy.items() if k != "nexusforge"})
    rules = policy["nexusforge"]
    cloud = {}
    if allow_remote:
        for route in rules["cloud"]:
            name = route["key_env"]
            if env.get(name, "").strip():
                cloud[route["id"]] = {
                    "model": route["provider"] + "/" + model(env, route["model_env"], route["default_model"]),
                    "api_key": "os.environ/" + name,
                    "timeout": 6,
                }
    # Each public alias selects one primary. Canonical fallback groups are shared
    # by aliases; LiteLLM tracks cooldown by deployment, not by vendor account.
    aliases = rules["aliases"]
    fallback_list = []
    internal = {}
    for alias in aliases:
        if alias == "local-fallback":
            continue
        chain = [p for p in rules["order"][alias] if p in cloud or p == "local-fallback"]
        first, *rest = chain
        routes[alias] = dict(cloud[first] if first in cloud else routes[first])
        for item in rest:
            if item in cloud:
                internal[item] = cloud[item]
        if rest:
            fallback_list.append({alias: [("upstream-" + p) if p in cloud else p for p in rest]})
    for name, params in internal.items():
        routes["upstream-" + name] = params
    settings["model_list"] = [{"model_name": name, "litellm_params": params} for name, params in routes.items()]
    settings["router_settings"]["fallbacks"] = fallback_list
    return settings


def main():
    here = Path(__file__).resolve().parent
    try:
        effective = compile_config(yaml.safe_load((here / "config.yaml").read_text()), os.environ)
    except ValueError as exc:
        sys.exit(str(exc))
    fd, path = tempfile.mkstemp(prefix="nexusforge-litellm-", suffix=".yaml")
    with os.fdopen(fd, "w") as handle:
        yaml.safe_dump(effective, handle, sort_keys=False)
    # Live upstream probes are separate from HTTP liveness; do not make model requests here.
    os.execvp("litellm", ["litellm", "--config", path, "--host", "0.0.0.0", "--port", "4000"])


if __name__ == "__main__":
    main()
