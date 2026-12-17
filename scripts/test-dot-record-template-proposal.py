"""Parser and pinned-file negative controls for recording a local proposal."""
import importlib.util
import json
import pathlib
import tempfile
import unittest

spec = importlib.util.spec_from_file_location(
    "recorder", pathlib.Path(__file__).with_name("dot-record-template-proposal.py"))
recorder = importlib.util.module_from_spec(spec)
spec.loader.exec_module(recorder)


class ProposalTest(unittest.TestCase):
    def test_only_exact_template_request_is_accepted(self):
        request = dict(schema="nexusforge-local-replay/v1", operation="portfolio-template-replay",
                       source_repository="niknight1403/Nexusforge", revision="a"*40)
        self.assertEqual("a"*40, recorder.parse_request(json.dumps(request).encode()))
        for invalid in [dict(request, operation="portfolio-replay"), dict(request, command="external"),
                        dict(request, revision="main"), dict(request, source_repository="other/project")]:
            with self.assertRaises(ValueError):
                recorder.parse_request(json.dumps(invalid).encode())
        duplicate = json.dumps(request).replace('"revision":', '"revision":"ignore","revision":')
        with self.assertRaises(ValueError):
            recorder.parse_request(duplicate.encode())

    def test_model_output_is_not_executable_input(self):
        good = b'strings.TrimSpace(content)==""\n\n> EOF by user\n\n\n'
        self.assertEqual('strings.TrimSpace(content)==""', recorder.parse_proposal(good))
        for bad in [b'strings.Contains(content)==""\n', b'other(content)==""\n',
                    good + b'extra command', b'strings.TrimSpace(other)==""\n', b'x' * 4097]:
            with self.assertRaises(ValueError):
                recorder.parse_proposal(bad)

    def test_refuses_unpinned_or_oversized_runtime_bytes(self):
        with tempfile.TemporaryDirectory() as tmp:
            src = pathlib.Path(tmp, "input")
            src.write_bytes(b"synthetic data")
            with self.assertRaisesRegex(ValueError, "checksum"):
                recorder.checked_copy(src, pathlib.Path(tmp, "not-pinned"), "0"*64, 100)
            with self.assertRaisesRegex(ValueError, "size"):
                recorder.checked_copy(src, pathlib.Path(tmp, "too-big"), "0"*64, 2)


if __name__ == "__main__":
    unittest.main()
