#!/usr/bin/env python3
"""Read committed NexusForge snapshots; never print finding filenames or content."""
import argparse
import os
import re
import subprocess
import sys
from pathlib import PurePosixPath

# High-confidence patterns are intentionally not a comprehensive secret scanner.
LITERALS = (
    r"sk-[A-Za-z0-9]{20,}|sk_live_[A-Za-z0-9]{16,}|whsec_[A-Za-z0-9]{16,}"
    r"|gh[pousr]_[A-Za-z0-9]{30,}|github_pat_[A-Za-z0-9_]{30,}|AKIA[0-9A-Z]{16}"
    r"|xox[baprs]-[A-Za-z0-9-]{10,}|AIza[0-9A-Za-z_-]{30,}"
    r"|-----BEGIN ([A-Z0-9]+ )*PRIVATE KEY-----"
)
SHA = re.compile(rb"[0-9a-f]{40}|[0-9a-f]{64}")
MAX_COMMITS = 50
BUILD_PARTS = {".gradle", "__pycache__", "build", "dist", "node_modules"}
CREDENTIAL_SUFFIXES = {".key", ".pem", ".p12", ".pfx", ".jks", ".keystore"}
BUILD_SUFFIXES = {".apk", ".aab", ".pyc"}


class CheckFailed(Exception):
    """Sanitized failure; do not propagate Git stderr to CI."""


def git(*args, accept=(0,)):
    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
    env.update(GIT_OPTIONAL_LOCKS="0", GIT_NO_LAZY_FETCH="1",
               GIT_ALLOW_PROTOCOL="", GIT_CONFIG_GLOBAL=os.devnull,
               GIT_CONFIG_NOSYSTEM="1", LC_ALL="C")
    try:
        p = subprocess.run(["git", "--no-pager", "--no-replace-objects", *args],
                           env=env, stdout=subprocess.PIPE,
                           stderr=subprocess.DEVNULL, timeout=30, check=False)
    except (OSError, subprocess.TimeoutExpired) as exc:
        raise CheckFailed("Git execution failed or timed out") from exc
    if p.returncode not in accept:
        raise CheckFailed("Git verification failed; check the commit or checkout")
    return p


def commit(ref):
    value = git("rev-parse", "--verify", "--end-of-options", ref + "^{commit}").stdout.strip()
    if not SHA.fullmatch(value):
        raise CheckFailed("invalid Git object identifier")
    return value.decode("ascii")


def refs(head, base):
    head = commit(head)
    if base is None or re.fullmatch(r"0{40}|0{64}", base):
        return [head]
    base = commit(base)
    listing = git("rev-list", "--max-count=" + str(MAX_COMMITS + 1), base + ".." + head).stdout.splitlines()
    if len(listing) > MAX_COMMITS:
        raise CheckFailed("commit range too large; split the change into at most 50 commits")
    if any(not SHA.fullmatch(ref) for ref in listing):
        raise CheckFailed("invalid commit range")
    return list(dict.fromkeys([head, *(ref.decode("ascii") for ref in listing)]))


def bucket(path, mode):
    lower = path.lower()
    name = lower.rsplit("/", 1)[-1]
    suffix = PurePosixPath(name).suffix
    if path == ".env.example":
        return None if mode in {b"100644", b"100755"} else "credential-path"
    if (name == ".env" or name.startswith(".env.") or name.startswith(
            ("id_rsa", "id_ed25519", "credentials", "secrets")) or suffix in CREDENTIAL_SUFFIXES):
        return "credential-path"
    if (BUILD_PARTS.intersection(lower.split("/")) or suffix in BUILD_SUFFIXES
            or lower in {"nexusforge", "data/nexus-graph.json"}):
        return "generated-artifact"
    return None


def scan(ref):
    hits = {"credential-path": 0, "generated-artifact": 0}
    tree = git("ls-tree", "-r", "--full-tree", "-z", ref).stdout
    for entry in tree.split(b"\0"):
        if not entry:
            continue
        meta, sep, path = entry.partition(b"\t")
        fields = meta.split()
        if not sep or len(fields) != 3 or not path:
            raise CheckFailed("invalid Git tree metadata")
        marker = bucket(path.decode("utf-8", "surrogateescape"), fields[0])
        if marker:
            hits[marker] += 1
    if any(hits.values()):
        print(f"FAIL {ref[:12]}: credential paths={hits['credential-path']}, "
              f"generated artifacts={hits['generated-artifact']}; contents not scanned")
        return False

    # git grep -l prints only its matching file names, captured here. The
    # output is consumed as a count and never appears in diagnostics.
    found = git("grep", "--no-color", "-I", "-l", "-z", "-E", "-e", LITERALS,
                ref, "--", accept=(0, 1))
    if found.returncode == 0:
        count = found.stdout.count(b"\0")
        print(f"FAIL {ref[:12]}: credential-pattern matches in {count} tracked file(s); rotate genuine credentials")
        return False
    return True


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--head", default="HEAD")
    parser.add_argument("--base")
    args = parser.parse_args()
    try:
        trees = refs(args.head, args.base)
        for ref in trees:
            if not scan(ref):
                return 1
    except CheckFailed as exc:
        print(f"FAIL hygiene: {exc}", file=sys.stderr)
        return 2
    print(f"PASS hygiene: {len(trees)} committed tree(s) checked; no findings in covered rules")
    return 0


if __name__ == "__main__":
    sys.exit(main())
