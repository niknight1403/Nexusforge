"""Export a bounded Go-only subset of the pinned tree, never the source .git."""
import io
import os
from pathlib import Path, PurePosixPath
import re
import subprocess
import sys
import tarfile

MAX_ARCHIVE = 16 << 20
MAX_FILES = 400
MAX_FILE = 256 << 10
SEGMENT = re.compile(r"[A-Za-z0-9_][A-Za-z0-9_.-]*", re.ASCII)
PRIVATE = re.compile(r"secret|credential|password|token|key(store)?\b|cert(ificate)?\b", re.I)


def paths(tree):
    for entry in tree:
        parts = entry.name.split("/")
        if parts[0] != "src":
            raise ValueError("unexpected archive prefix")
        parts = parts[1:]
        if not parts or not all(SEGMENT.fullmatch(p) for p in parts):
            continue
        rel = PurePosixPath(*parts)
        if PRIVATE.search(str(rel)) or {"vendor", "node_modules", "testdata"}.intersection(parts):
            continue
        if entry.isreg() and (rel.suffix == ".go" or str(rel) in ("go.mod", "go.sum")):
            if entry.size > MAX_FILE or entry.mode & 0o111:
                raise ValueError("oversized or executable Go input")
            yield entry, rel
        elif not entry.isdir() and rel.suffix == ".go":
            raise ValueError("nonregular Go source")


def read_bounded(cmd, env, limit):
    with subprocess.Popen(cmd, env=env, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL) as git:
        raw = git.stdout.read(limit + 1)
        if len(raw) > limit:
            git.kill()
            raise ValueError("Git output exceeded its limit")
        if git.wait() != 0:
            raise ValueError("snapshot unavailable")
    return raw


def selected_paths(tree_records):
    selected = []
    for record in tree_records.split(b"\x00"):
        if not record:
            continue
        meta, name = record.split(b"\t", 1)
        try:
            path = name.decode("ascii")
        except UnicodeDecodeError:
            continue
        parts = path.split("/")
        if not all(SEGMENT.fullmatch(p) for p in parts):
            continue
        if PRIVATE.search(path) or {"vendor", "node_modules", "testdata"}.intersection(parts):
            continue
        if PurePosixPath(path).suffix != ".go" and path not in ("go.mod", "go.sum"):
            continue
        mode, kind, _ = meta.split()
        if mode != b"100644" or kind != b"blob":
            raise ValueError("nonregular or executable Go input")
        selected.append(path)
    if len(selected) > MAX_FILES or len(set(selected)) != len(selected) or "go.mod" not in selected:
        raise ValueError("Go snapshot missing or excessive")
    return selected


def stage(src, sha, dest):
    if re.fullmatch(r"[a-f0-9]{40}", sha) is None:
        raise ValueError("exact commit required")
    # Keep only PATH and disable Git configuration inherited from the launcher.
    env = {"PATH": os.environ["PATH"], "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null",
           "GIT_NO_LAZY_FETCH": "1", "GIT_ALLOW_PROTOCOL": "", "GIT_TERMINAL_PROMPT": "0"}
    cmd = ["git", "--no-replace-objects", "--literal-pathspecs", "-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false", "-C", src]
    head = subprocess.check_output(cmd + ["rev-parse", "--verify", "HEAD"], env=env, stderr=subprocess.DEVNULL, text=True).strip()
    if head != sha:
        raise ValueError("checkout revision does not match")
    metadata = read_bounded(cmd + ["ls-tree", "-r", "-z", "--full-tree", sha], env, 4 << 20)
    selected = selected_paths(metadata)
    raw = read_bounded(cmd + ["archive", "--format=tar", "--prefix=src/", sha, "--", *selected],
                       env, MAX_ARCHIVE)
    with tarfile.open(fileobj=io.BytesIO(raw), mode="r:") as tree:
        manifest = list(paths(tree))
        relative = [str(rel) for _, rel in manifest]
        if len(set(relative)) != len(relative) or set(relative) != set(selected):
            raise ValueError("Go snapshot missing or excessive")
        for entry, rel in manifest:
            out = dest.joinpath(*rel.parts)
            out.parent.mkdir(mode=0o755, parents=True, exist_ok=True)
            out.write_bytes(tree.extractfile(entry).read())
            out.chmod(0o644)


if __name__ == "__main__":
    try:
        stage(sys.argv[1], sys.argv[2], Path(sys.argv[3]))
    except (ValueError, OSError, tarfile.TarError, subprocess.SubprocessError) as error:
        print("Isolated Go snapshot could not be prepared:", type(error).__name__, file=sys.stderr)
        raise SystemExit(1)
