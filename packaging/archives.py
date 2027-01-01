"""Переносимые архивы и рецепт Arch для тех же бинарных файлов, что в установщиках."""

import gzip
import hashlib
import io
from pathlib import Path
import sys
import tarfile
import zipfile

from release import archive_name, validate


def archive(target, files):
    if target.suffix == ".zip":
        with zipfile.ZipFile(target, "w") as out:
            for name, path in files.items():
                entry = zipfile.ZipInfo(name)
                entry.create_system = 3
                entry.external_attr = (0o100755 if name.endswith(".exe") else 0o100644) << 16
                out.writestr(entry, path.read_bytes(), compress_type=zipfile.ZIP_DEFLATED)
        return
    with target.open("wb") as stream, gzip.GzipFile(filename="", fileobj=stream, mode="wb", mtime=0) as gz:
        with tarfile.open(fileobj=gz, mode="w") as out:
            for name, path in files.items():
                info = tarfile.TarInfo(name)
                data = path.read_bytes()
                info.size = len(data)
                info.mode = 0o644 if name.endswith((".md", ".png")) else 0o755
                out.addfile(info, io.BytesIO(data))


def package(tag, directory):
    template = Path(__file__).with_name("PKGBUILD.in").read_text()
    recipe = template.replace("@TAG@", tag).replace("@VERSION@", tag[1:].replace("-", "_"))
    for arch in ("amd64", "arm64"):
        source = directory / archive_name(tag, "linux", arch)
        digest = hashlib.sha256(source.read_bytes()).hexdigest()
        recipe = recipe.replace(f"@SHA256_{arch}@", digest)
    (directory / "PKGBUILD").write_text(recipe)


def build(tag, directory, root):
    validate(tag)
    docs = {name: root / name for name in ("readme.md", "readme.en.md", "mcp.md", "changelog.md")}
    for image in sorted((root / "docs/images").glob("*.png")):
        docs[image.relative_to(root).as_posix()] = image
    for system in ("linux", "darwin", "windows"):
        suffix = ".exe" if system == "windows" else ""
        for arch in ("amd64", "arm64"):
            files = {f"{variant}{suffix}": directory / f"{variant}-{system}-{arch}{suffix}"
                     for variant in ("doctor", "doctor-minimal")}
            archive(directory / archive_name(tag, system, arch), files | docs)
    package(tag, directory)


if __name__ == "__main__":
    build(sys.argv[1], Path(sys.argv[2]), Path.cwd())
