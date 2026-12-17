"""Exercise narrow Git archive selection on real temporary repositories."""
import importlib.util
import os
from pathlib import Path
import subprocess
import tempfile
import unittest

spec = importlib.util.spec_from_file_location("dot_stage", Path(__file__).with_name("dot_stage_go.py"))
project = importlib.util.module_from_spec(spec)
spec.loader.exec_module(project)


class SelectiveArchive(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory()
        self.addCleanup(self.temp.cleanup)
        root = Path(self.temp.name)
        self.repo, self.dest = root / "repo", root / "destination"
        self.repo.mkdir()
        self.dest.mkdir()
        self.git("init", "--quiet", "--template=")
        (self.repo / "go.mod").write_text("module verify.test/project\n\ngo 1.23\n")
        (self.repo / "example.go").write_text("package verify\n")

    def git(self, *args):
        env = {"PATH": os.environ["PATH"], "GIT_CONFIG_NOSYSTEM": "1", "GIT_CONFIG_GLOBAL": "/dev/null"}
        return subprocess.check_output(
            ["git", "-c", "core.hooksPath=/dev/null", "-C", str(self.repo), *args], env=env, text=True,
        ).strip()

    def commit(self):
        self.git("add", ".")
        self.git("-c", "user.name=Test", "-c", "user.email=test@example.test", "commit", "-qm", "fixture")
        return self.git("rev-parse", "HEAD")

    def test_large_unrelated_assets_and_private_go_are_not_archived(self):
        with (self.repo / "splash.webp").open("wb") as file:
            file.truncate(project.MAX_ARCHIVE + 1024)
        (self.repo / "token.go").write_text("package verify\n")
        sha = self.commit()
        project.stage(str(self.repo), sha, self.dest)
        self.assertEqual(["example.go", "go.mod"], sorted(p.name for p in self.dest.iterdir()))

    def test_checkout_revision_mismatch_is_rejected(self):
        self.commit()
        with self.assertRaisesRegex(ValueError, "revision"):
            project.stage(str(self.repo), "0" * 40, self.dest)
        self.assertEqual([], list(self.dest.iterdir()))

    def test_go_symlink_is_rejected_not_followed(self):
        (self.repo / "linked.go").symlink_to("example.go")
        sha = self.commit()
        with self.assertRaisesRegex(ValueError, "nonregular"):
            project.stage(str(self.repo), sha, self.dest)
        self.assertEqual([], list(self.dest.iterdir()))


if __name__ == "__main__":
    unittest.main()
