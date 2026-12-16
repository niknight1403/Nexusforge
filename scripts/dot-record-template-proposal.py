"""Record a new, CPU-only proposal for the fixed portfolio-template task."""
import argparse
import hashlib
import json
import os
import pathlib
import re
import resource
import subprocess
import tarfile
import tempfile

RUNTIME_SHA = "d7de277f65d7238fd8751d9e784e20a87e6db1b2c89204f0d042378ad310c805"
MODEL_SHA = "1d9614638d18024d0fbb36575a15f1302a3adf044df10345688ec4f6e1c4ff32"
PROMPT_SHA = "efcd1818c952dbeb74dd86199df9f063b502221b6024d74eba38c710b8d0ec95"
GRAMMAR_SHA = "2813d9fa7752f3463569ae0fa21920de6a49d550ecb4e8f96bfd4b8f501e09a8"
REPO = "niknight1403/Nexusforge"
OPERATION = "portfolio-template-replay"


def require(condition, reason):
    if not condition:
        raise ValueError(reason)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def unique(pairs):
    out = {}
    for key, value in pairs:
        require(key not in out, "Duplicate request field.")
        out[key] = value
    return out


def parse_request(data):
    require(0 < len(data) <= 4096, "Invalid descriptor size.")
    doc = json.loads(data.decode("utf-8"), object_pairs_hook=unique)
    require(isinstance(doc, dict) and set(doc) == {"schema", "operation", "source_repository", "revision"},
            "Invalid descriptor fields.")
    require(doc["schema"] == "nexusforge-local-replay/v1" and doc["operation"] == OPERATION
            and doc["source_repository"] == REPO, "Descriptor is not the fixed template operation.")
    revision = doc["revision"]
    require(isinstance(revision, str) and re.fullmatch(r"[a-f0-9]{40}", revision), "Invalid revision.")
    return revision


def parse_proposal(raw):
    require(0 < len(raw) <= 4096, "Unexpected model output length.")
    match = re.fullmatch(rb'(strings\.(?:TrimSpace|ToLower|ToUpper|Clone)\(content\)=="")\n'
                         rb'(?:\n> EOF by user\n\n\n)?', raw)
    require(match is not None, "Model output is outside the permitted expression format.")
    return match[1].decode("ascii")


def checked_copy(path, out, expected, limit):
    require(path.is_file() and not path.is_symlink(), "Use a regular local tool file.")
    sha = hashlib.sha256()
    count = 0
    with path.open("rb") as src, out.open("xb") as dst:
        while chunk := src.read(1024 * 1024):
            count += len(chunk)
            require(count <= limit, "Tool input exceeds allowed size.")
            sha.update(chunk)
            dst.write(chunk)
    require(sha.hexdigest() == expected, "Pinned tool checksum does not match.")


def committed_template(checkout, revision):
    env = {"PATH": "/usr/bin:/bin", "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null"}

    def git(*args):
        return subprocess.check_output(["/usr/bin/git", "-C", str(checkout), *args],
                                       env=env, timeout=8, stderr=subprocess.DEVNULL)

    require(git("rev-parse", "--show-toplevel").decode().strip() == str(checkout), "Use the repository root.")
    require(git("rev-parse", "HEAD").decode().strip() == revision, "Local checkout is not the requested commit.")

    def read_blob(path):
        entry = git("ls-tree", revision, "--", path).decode().strip()
        match = re.fullmatch(r"100(?:644|755) blob ([a-f0-9]{40})\t" + re.escape(path), entry)
        require(match is not None, "Expected a committed regular file.")
        blob = match[1]
        require(0 < int(git("cat-file", "-s", blob)) < 4096, "Unexpected file size.")
        return git("cat-file", "blob", blob)

    require(read_blob("go.mod").splitlines()[0] == b"module github.com/niknight1403/Nexusforge",
            "Wrong Go project.")
    source = read_blob("internal/portfolio/templates.go")
    require(source.count(b'content==""') == 1, "The known validation expression was not found.")
    return digest(source)


def limits():
    resource.setrlimit(resource.RLIMIT_FSIZE, (64 * 1024, 64 * 1024))
    resource.setrlimit(resource.RLIMIT_CPU, (85, 90))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--record-template", action="store_true", required=True)
    parser.add_argument("--checkout", type=pathlib.Path, required=True)
    parser.add_argument("--request", type=pathlib.Path, required=True)
    parser.add_argument("--runtime-archive", type=pathlib.Path, required=True)
    parser.add_argument("--model", type=pathlib.Path, required=True)
    parser.add_argument("--new-proposal", type=pathlib.Path, required=True)
    options = parser.parse_args()
    checkout = options.checkout.resolve(strict=True)
    output = options.new_proposal.resolve()
    require(options.new_proposal.suffix == ".json" and not options.new_proposal.is_symlink()
            and not output.exists() and output.parent.is_dir()
            and not output.is_relative_to(checkout), "Choose a new JSON path outside the checkout.")
    require(options.request.is_file() and not options.request.is_symlink(), "Use a regular request file.")
    with options.request.open("rb") as stream:
        revision = parse_request(stream.read(4097))
    source_sha = committed_template(checkout, revision)
    fixtures = pathlib.Path(__file__).resolve().with_name("fixtures")
    with tempfile.TemporaryDirectory() as tmp:
        work = pathlib.Path(tmp)
        prompt, grammar = work / "prompt.txt", work / "grammar.gbnf"
        checked_copy(fixtures / "local-qwen-nexus-template-prompt.txt", prompt, PROMPT_SHA, 4096)
        checked_copy(fixtures / "local-qwen-nexus-template-grammar.gbnf", grammar, GRAMMAR_SHA, 4096)
        bundle, model = work / "runtime.tgz", work / "model.gguf"
        checked_copy(options.runtime_archive, bundle, RUNTIME_SHA, 30 * 1024**2)
        checked_copy(options.model, model, MODEL_SHA, 550 * 1024**2)
        with tarfile.open(bundle, "r:gz") as archive:
            archive.extractall(work, filter="data")
        runtime = work / "llama-b13304"
        with (work / "output.txt").open("xb") as out, (work / "diagnostic.txt").open("xb") as diag:
            subprocess.run(
                [str(runtime / "llama-completion"), "-m", str(model), "-f", str(prompt),
                 "--grammar-file", str(grammar), "--no-display-prompt", "--temp", "0",
                 "--seed", "42", "-n", "40", "-c", "768", "-t", "2", "-ngl", "0"],
                cwd=work, env={"PATH": "/usr/bin:/bin", "HOME": str(work), "LD_LIBRARY_PATH": str(runtime)},
                stdin=subprocess.DEVNULL, stdout=out, stderr=diag, preexec_fn=limits, timeout=95, check=True,
            )
        raw = (work / "output.txt").read_bytes()
        proposal = {"state": "proposal_unverified", "operation": OPERATION, "source_repository": REPO,
                    "revision": revision, "source_sha256": source_sha, "expression": parse_proposal(raw),
                    "model_sha256": MODEL_SHA, "runtime_archive_sha256": RUNTIME_SHA,
                    "prompt_sha256": PROMPT_SHA, "grammar_sha256": GRAMMAR_SHA,
                    "response_sha256": digest(raw), "inference": "fresh_local_cpu",
                    "tests_executed": False, "applied": False, "publish_allowed": False}
        require(committed_template(checkout, revision) == source_sha, "Checkout changed during inference.")
    encoded = (json.dumps(proposal, sort_keys=True) + "\n").encode()
    fd, temp = tempfile.mkstemp(prefix=".nexus-proposal-", dir=output.parent)
    try:
        with os.fdopen(fd, "wb") as stream:
            stream.write(encoded)
        os.link(temp, output)
    finally:
        os.unlink(temp)
    print("Unverified local proposal SHA-256:", digest(encoded))


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, tarfile.TarError, subprocess.SubprocessError) as error:
        raise SystemExit("Local proposal not confirmed; no success evidence was written.") from error
