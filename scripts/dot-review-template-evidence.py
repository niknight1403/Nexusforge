"""Verify three bounded NexusForge template evidence files without running them."""
import argparse
import hashlib
import json
import os
import pathlib
import re
import runpy
import stat

recorder = runpy.run_path(str(pathlib.Path(__file__).with_name("dot-record-template-proposal.py")))
SHA256 = re.compile(r"[a-f0-9]{64}")


def require(ok):
    if not ok:
        raise ValueError("Evidence does not match the selected template run.")


def read(path):
    with os.fdopen(os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK), "rb") as stream:
        require(stat.S_ISREG(os.fstat(stream.fileno()).st_mode))
        raw = stream.read(16385)
    require(0 < len(raw) <= 16384)
    item = json.loads(raw.decode("utf-8"), object_pairs_hook=recorder["unique"])
    require(isinstance(item, dict))
    return item, hashlib.sha256(raw).hexdigest()


def sha(value):
    return isinstance(value, str) and SHA256.fullmatch(value) is not None


def verify(revision, lineage_sha, proposal_path, receipt_path, lineage_path):
    require(re.fullmatch(r"[a-f0-9]{40}", revision) is not None and sha(lineage_sha))
    lineage, digest = read(lineage_path)
    require(digest == lineage_sha)
    proposal, proposal_sha = read(proposal_path)
    receipt, receipt_sha = read(receipt_path)
    require(lineage.get("proposal_sha256") == receipt.get("input_proposal_sha256") == proposal_sha)
    require(lineage.get("receipt_sha256") == receipt_sha)
    require(all(item.get("revision") == revision for item in (proposal, receipt, lineage)))
    require(all(item.get("publish_allowed") is False for item in (proposal, receipt, lineage)))
    require(lineage.get("event") == "pinned_cpu_inference_then_isolated_go_tests"
            and lineage.get("inference_network") == "namespace_loopback_only")
    require(proposal.get("source_repository") == receipt.get("source_repository") == recorder["REPO"])
    require(proposal.get("operation") == receipt.get("operation") == recorder["OPERATION"])
    require(proposal.get("state") == "proposal_unverified" and proposal.get("tests_executed") is False
            and proposal.get("applied") is False and proposal.get("inference") == "fresh_local_cpu")
    require(sha(proposal.get("source_sha256")) and sha(receipt.get("patch_sha256")))
    for name in ("model", "prompt", "grammar"):
        require(proposal.get(name + "_sha256") == receipt.get(name + "_sha256") == recorder[name.upper() + "_SHA"])
    require(proposal.get("runtime_archive_sha256") == recorder["RUNTIME_SHA"])
    expression = proposal["expression"]
    require(isinstance(expression, str))
    line = expression.encode("ascii") + b"\n"
    require(recorder["parse_proposal"](line) == expression)
    response = proposal.get("response_sha256")
    require(response == receipt.get("response_sha256") == lineage.get("model_response_sha256"))
    require(response in {recorder["digest"](line), recorder["digest"](line+b"\n> EOF by user\n\n\n")})
    require(receipt.get("source_scope") == "actual_project_checkout"
            and receipt.get("state") == "isolated_go_test_passed"
            and receipt.get("edit_origin") == "locally_supplied_proposal"
            and receipt.get("inference_provenance") == "supplied_not_attested"
            and receipt.get("live_inference_in_ci") is False
            and receipt.get("tested_package") == "./internal/portfolio"
            and receipt.get("network") == "none"
            and all(receipt.get(k) is True for k in ("tests_executed", "baseline_nonzero", "source_checkout_unchanged")))
    paths = receipt.get("changed_paths")
    require(isinstance(paths, list) and len(paths) == 2 and
            set(paths) == {"internal/portfolio/templates.go", "internal/portfolio/templates_test.go"})
    return {
        "schema": "nexusforge-template-review/v1", "repository": recorder["REPO"], "revision": revision,
        "expression": expression, "patch_sha256": receipt["patch_sha256"], "lineage_sha256": digest,
        "reported_test": "isolated_go_test_passed", "digest_chain_matched": True,
        "producer_identity_verified": False, "applied": False, "publish_allowed": False,
    }


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--revision", required=True)
    parser.add_argument("--expected-lineage-sha256", required=True, help="Obtain from a trusted source independently of the files.")
    parser.add_argument("--proposal", required=True)
    parser.add_argument("--receipt", required=True)
    parser.add_argument("--lineage", required=True)
    opts = parser.parse_args()
    try:
        report = verify(opts.revision, opts.expected_lineage_sha256, opts.proposal, opts.receipt, opts.lineage)
    except (OSError, ValueError, TypeError, KeyError) as exc:
        raise SystemExit("Evidence rejected. No review report created.") from exc
    print(json.dumps(report, sort_keys=True))
