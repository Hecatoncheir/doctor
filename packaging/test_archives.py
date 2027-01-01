import hashlib
from pathlib import Path
import tempfile
import tarfile
import unittest
import zipfile

from archives import build
from release import archive_name, check_assets


class ArchivesTest(unittest.TestCase):
    def test_artifacts(self):
        tag = "v1.2.3-rc.2"
        with tempfile.TemporaryDirectory() as work:
            root = Path(work)
            dist = root / "dist"
            dist.mkdir()
            (root / "docs/images").mkdir(parents=True)
            for doc in ("readme.md", "readme.en.md", "mcp.md", "changelog.md", "docs/images/report-en.png"):
                (root / doc).write_text(doc)
            for arch in ("amd64", "arm64"):
                for system in ("linux", "windows", "darwin"):
                    ext = ".exe" if system == "windows" else ""
                    for variant in ("doctor", "doctor-minimal"):
                        name = f"{variant}-{system}-{arch}{ext}"
                        (dist / name).write_text(name)
                (dist / f"Doctor-{tag}-linux-{arch}.run").write_bytes(b"setup")
                (dist / f"Doctor-{tag}-windows-{arch}-setup.exe").write_bytes(b"setup")
            (dist / "official.wasm").write_bytes(b"wasm")
            (dist / f"Doctor-{tag}-macos-universal.dmg").write_bytes(b"setup")
            build(tag, dist, root)
            for suffix in ("linux-amd64.run", "windows-amd64-setup.exe", "macos-universal.dmg"):
                desktop = dist / f"Doctor-Desktop-{tag}-{suffix}"
                desktop.touch()
                with self.assertRaises(ValueError):
                    check_assets(tag, dist)
                desktop.write_bytes(b"setup")
            check_assets(tag, dist)
            recipe = (dist / "PKGBUILD").read_text()
            self.assertIn("pkgver=1.2.3_rc.2", recipe)
            self.assertIn("readme.en.md", recipe)
            self.assertIn("docs/images/*.png", recipe)
            for arch in ("amd64", "arm64"):
                for os in ("linux", "darwin"):
                    path = dist / archive_name(tag, os, arch)
                    with tarfile.open(path) as archive:
                        self.assertEqual(archive.getmember("docs/images/report-en.png").mode, 0o644)
                        self.assertEqual(archive.extractfile("readme.en.md").read(), b"readme.en.md")
                        self.assertEqual(archive.getmember("doctor").mode, 0o755)
                        self.assertEqual(archive.extractfile("doctor").read(), f"doctor-{os}-{arch}".encode())
                    if os == "linux":
                        self.assertIn(hashlib.sha256(path.read_bytes()).hexdigest(), recipe)
                with zipfile.ZipFile(dist / archive_name(tag, "windows", arch)) as archive:
                    self.assertIn("docs/images/report-en.png", archive.namelist())
                    self.assertEqual(archive.read("readme.en.md"), b"readme.en.md")
                    self.assertEqual(archive.read("doctor-minimal.exe"), f"doctor-minimal-windows-{arch}.exe".encode())
            first = (dist / "PKGBUILD").read_bytes()
            build(tag, dist, root)
            self.assertEqual(first, (dist / "PKGBUILD").read_bytes())
            (dist / "PKGBUILD").unlink()
            with self.assertRaises(ValueError):
                check_assets(tag, dist)
