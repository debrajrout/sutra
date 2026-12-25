"""Exercise the link checker against small, isolated Git checkouts."""
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path


class CheckDocsTest(unittest.TestCase):
    def check_page(self, text):
        with tempfile.TemporaryDirectory() as directory:
            root = Path(directory)
            subprocess.run(["git", "init", "-q"], cwd=root, check=True)
            (root / "scripts").mkdir()
            checker = root / "scripts" / "check-docs.py"
            shutil.copyfile(Path(__file__).with_name(checker.name), checker)
            (root / "page.md").write_text(text, encoding="utf-8")
            return subprocess.run(
                [sys.executable, checker], cwd=root, capture_output=True, text=True
            )

    def test_inner_markers_do_not_expose_sample_links(self):
        for outer, inner in [("````", "```"), ("~~~", "```"), ("```", "~~~~")]:
            with self.subTest(outer=outer, inner=inner):
                result = self.check_page(
                    f"{outer}\n{inner}md\n[sample](missing.md)\n{inner}\n{outer}\n"
                    "[real](broken.md)\n"
                )
                self.assertEqual(result.returncode, 1, result.stderr)
                broken = [line for line in result.stdout.splitlines() if "broken local link" in line]
                self.assertEqual(broken, ["page.md:6: broken local link broken.md"])

    def test_only_a_bare_fence_at_least_as_long_can_close(self):
        result = self.check_page(
            "~~~~md\n~~~\n[sample](short.md)\n~~~~more\n[sample](info.md)\n"
            "  ~~~~~  \n[real](page.md)\n"
        )
        self.assertEqual(result.returncode, 0, result.stderr + result.stdout)
        self.assertIn("Checked 1 relative links, 0 errors", result.stdout)


if __name__ == "__main__":
    unittest.main()
