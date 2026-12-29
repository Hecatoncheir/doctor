import tempfile
import unittest
from pathlib import Path

from release import notes, validate


class ReleaseTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.log = self.root / "changelog.md"

    def test_exact_section(self):
        self.log.write_text(
            "# Изменения\n## [1.2.30]\nЛишнее\n## v1.2.3-rc.1\nПроба\n"
            "## [1.2.3] - 2026-01-01\n\n### Исправления\n\n- Тест\n\n"
            "## v1.2.2\nСтарое\n"
        )
        self.assertEqual(notes("v1.2.3", self.root), "### Исправления\n\n- Тест")
        self.assertEqual(notes("v1.2.3-rc.1", self.root), "Проба")
        self.assertEqual(notes("v1.2.2", self.root), "Старое")

    def test_optional_notes(self):
        self.assertEqual(notes("v1.2.3", self.root), "")
        self.log.write_text("## v1.2.3\n\n## [v1.2.2]\nСтарое\n")
        self.assertEqual(notes("v1.2.3", self.root), "")
        self.assertEqual(notes("v1.2.4", self.root), "")

    def test_tags(self):
        for tag in ("v1.2.3", "v0.0.0-ci.1"):
            validate(tag)
        for tag in ("sdk/v1.2.3", "v1.02.3", "v1.2.3-01", "v1.2.3rc", "v1.2.3/abc"):
            with self.assertRaises(ValueError):
                validate(tag)
