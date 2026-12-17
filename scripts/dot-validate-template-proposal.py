"""Verify the bounded, user-selected input for the isolated template tests."""
import json
import os
import pathlib
import runpy
import stat
import subprocess
import sys

rec = runpy.run_path(str(pathlib.Path(__file__).with_name("dot-record-template-proposal.py")))


def verify_proposal(path, expected, checkout, revision):
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as stream:
        if not stat.S_ISREG(os.fstat(stream.fileno()).st_mode):
            raise ValueError("Not a regular proposal file")
        data = stream.read(4097)
    if not 0 < len(data) <= 4096 or rec["digest"](data) != expected:
        raise ValueError("Unexpected proposal size or digest")
    proposal = json.loads(data.decode("utf-8"), object_pairs_hook=rec["unique"])
    expression = proposal["expression"]
    line = expression.encode("ascii") + b"\n"
    if rec["parse_proposal"](line) != expression:
        raise ValueError("Invalid proposal expression")
    response_hash = proposal["response_sha256"]
    if response_hash not in (rec["digest"](line), rec["digest"](line + b"\n> EOF by user\n\n\n")):
        raise ValueError("Expression and response digest disagree")
    fields = dict(state="proposal_unverified", operation=rec["OPERATION"], source_repository=rec["REPO"],
                  revision=revision, source_sha256=rec["committed_template"](checkout, revision),
                  expression=expression, model_sha256=rec["MODEL_SHA"], runtime_archive_sha256=rec["RUNTIME_SHA"],
                  prompt_sha256=rec["PROMPT_SHA"], grammar_sha256=rec["GRAMMAR_SHA"],
                  response_sha256=response_hash, inference="fresh_local_cpu",
                  tests_executed=False, applied=False, publish_allowed=False)
    if proposal != fields or any(proposal[k] is not False for k in ("tests_executed", "applied", "publish_allowed")):
        raise ValueError("Proposal metadata differs from the authorized operation")
    return expression, response_hash


if __name__ == "__main__":
    try:
        path, digest, checkout, revision = sys.argv[1:]
        print(*verify_proposal(path, digest, pathlib.Path(checkout), revision))
    except (OSError, ValueError, KeyError, TypeError, AttributeError, subprocess.SubprocessError):
        sys.exit("Invalid or mismatched local template proposal; no tests launched.")
