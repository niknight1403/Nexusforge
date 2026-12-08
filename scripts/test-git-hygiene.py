#!/usr/bin/env python3
"""Check the real Git hygiene entry point in isolated fixture repositories."""
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

CHECK = Path(__file__).with_name("check-git-hygiene.py").resolve()


class HygieneTests(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        self.env.update(GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull)
        self.git("init", "--quiet")
        self.git("config", "user.name", "Hygiene fixture")
        self.git("config", "user.email", "fixture@example.invalid")
        self.write(".env.example", "DEMO_URL=https://example.invalid\n")
        self.write("README.md", "# Fixture\n")
        self.baseline = self.commit()

    def git(self, *args):
        return subprocess.check_output(["git", *args], cwd=self.root, env=self.env,
                                       stderr=subprocess.DEVNULL, text=True).strip()

    def write(self, name, data):
        p = self.root / name
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(data, encoding="utf-8")

    def commit(self):
        self.git("add", "-A")
        self.git("commit", "-qm", "test snapshot")
        return self.git("rev-parse", "HEAD")

    def check(self, *args):
        return subprocess.run([sys.executable, CHECK, *args], cwd=self.root, env=self.env,
                              capture_output=True, text=True, timeout=15)

    def test_only_checks_committed_data_and_ignores_placeholder(self):
        self.write(".env", "UNTRACKED=not examined")
        self.write("README.md", "sk-" + "A" * 24)
        result = self.check()
        self.assertEqual(result.returncode, 0)
        self.assertIn("1 committed tree(s)", result.stdout)

    def test_credential_and_artifact_filenames_hidden(self):
        self.write("nested/.env.production", "never inspect this")
        self.write("nested/build/generated.dat", "generated")
        self.commit()
        result = self.check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("credential paths=1, generated artifacts=1; contents not scanned", result.stdout)
        for hidden in ["nested", ".env.production", "generated.dat", "never inspect this"]:
            self.assertNotIn(hidden, result.stdout + result.stderr)

    def test_values_file_names_and_context_are_redacted(self):
        fake = "ghp_" + "Z" * 36
        self.write("private-name.txt", "surrounding-context " + fake + "\n")
        self.write(".env.example", "-----BEGIN " + "OPENSSH PRIVATE KEY-----\n")
        self.commit()
        result = self.check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("matches in 2 tracked file(s)", result.stdout)
        for hidden in [fake, "private-name", "surrounding-context", ".env.example", "OPENSSH"]:
            self.assertNotIn(hidden, result.stdout + result.stderr)

    def test_catches_a_finding_removed_in_later_commit(self):
        self.write("scratch-notes.txt", "whsec_" + "B" * 26)
        flagged = self.commit()
        (self.root / "scratch-notes.txt").unlink()
        self.commit()
        self.assertEqual(self.check().returncode, 0)
        result = self.check("--base", self.baseline)
        self.assertEqual(result.returncode, 1)
        self.assertIn(flagged[:12], result.stdout)
        self.assertNotIn("scratch-notes", result.stdout + result.stderr)

    def test_path_policy_precedes_grep_even_for_symlink(self):
        (self.root / ".env.example").unlink()
        (self.root / ".env.example").symlink_to("/path-that-must-not-be-opened")
        self.commit()
        result = self.check()
        self.assertEqual(result.returncode, 1)
        self.assertIn("credential paths=1", result.stdout)
        self.assertNotIn("/path-that-must-not-be-opened", result.stdout + result.stderr)

    def test_bad_base_fails_closed_without_echo(self):
        result = self.check("--base", "unverified-secret-bearing-argument")
        self.assertEqual(result.returncode, 2)
        self.assertNotIn("secret-bearing", result.stdout + result.stderr)

    def test_oversize_range_fails_closed(self):
        for i in range(51):
            self.git("commit", "--allow-empty", "-qm", f"fixture commit {i}")
        result = self.check("--base", self.baseline)
        self.assertEqual(result.returncode, 2)
        self.assertIn("at most 50 commits", result.stderr)


if __name__ == "__main__":
    unittest.main()
