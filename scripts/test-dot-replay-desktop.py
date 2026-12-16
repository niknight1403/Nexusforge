"""Process-level controller tests; the Docker workflow separately tests the real runner."""
import hashlib
import importlib.util
import pathlib
import sys
import tempfile
import time
import unittest

spec = importlib.util.spec_from_file_location(
    "dot_replay_desktop", pathlib.Path(__file__).with_name("dot-replay-desktop.py")
)
module = importlib.util.module_from_spec(spec)
spec.loader.exec_module(module)


class ReplayTest(unittest.TestCase):
    def setUp(self):
        work = tempfile.TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.receipt = pathlib.Path(work.name) / "result.json"

    def replay(self, command):
        return module.Replay([sys.executable, "-c", command, str(self.receipt)], self.receipt)

    def settle(self, replay):
        end = time.monotonic() + 5
        while replay.state in ("running", "stopping") and time.monotonic() < end:
            replay.poll()
            time.sleep(0.01)
        self.assertNotIn(replay.state, ("running", "stopping"))

    def test_explicit_single_start_and_hash(self):
        replay = self.replay("import sys; open(sys.argv[1], 'xb').write(b'{}')")
        self.assertIsNone(replay.proc)
        replay.start()
        child = replay.proc
        self.addCleanup(child.wait, 6)
        replay.start()
        self.assertIs(child, replay.proc)
        self.settle(replay)
        self.assertEqual(replay.state, "passed")
        self.assertEqual(replay.digest, hashlib.sha256(b"{}").hexdigest())

    def test_stop_real_child_does_not_report_success(self):
        replay = self.replay("import time; time.sleep(4)")
        replay.start()
        self.addCleanup(replay.proc.wait, 6)
        replay.stop()
        self.assertEqual(replay.state, "stopping")
        self.settle(replay)
        self.assertEqual(replay.state, "stopped")
        self.assertFalse(self.receipt.exists())
        self.assertIsNone(replay.digest)

    def test_no_receipt_means_unconfirmed_even_after_zero_exit(self):
        replay = self.replay("pass")
        replay.start()
        self.addCleanup(replay.proc.wait, 6)
        self.settle(replay)
        self.assertEqual(replay.state, "failed")
        self.assertIsNone(replay.digest)

    def test_refuses_to_reuse_existing_receipt(self):
        self.receipt.write_text("unchanged")
        replay = self.replay("raise SystemExit(99)")
        replay.start()
        self.assertEqual(replay.state, "failed")
        self.assertIsNone(replay.proc)
        self.assertEqual(self.receipt.read_text(), "unchanged")

    def test_explicit_proposal_requires_separate_digest_without_starting(self):
        base = ["--checkout", ".", "--request", "request.json", "--trusted-binary", "runner",
                "--local-go-image", "sha256:" + "1" * 64, "--new-receipt", str(self.receipt)]
        proposal = self.receipt.with_name("proposal.json")
        for extra in (["--proposal", str(proposal)], ["--proposal-sha256", "d" * 64],
                      ["--proposal", str(proposal), "--proposal-sha256", "not-a-digest"]):
            with self.assertRaises(SystemExit):
                module.replay_from_args(base + extra)
        replay, fresh = module.replay_from_args(base + [
            "--proposal", str(proposal), "--proposal-sha256", "d" * 64])
        self.assertTrue(fresh)
        self.assertEqual(replay.argv[-3:], ("--proposal", str(proposal), "d" * 64))
        self.assertIsNone(replay.proc)
        self.assertFalse(self.receipt.exists())


if __name__ == "__main__":
    unittest.main()
