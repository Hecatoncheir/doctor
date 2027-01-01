"""Подготовка описания выпуска и проверка комплекта перед публикацией."""

import re
import sys
from pathlib import Path


def validate(tag):
    number = r"(?:0|[1-9][0-9]*)"
    part = rf"(?:{number}|[0-9A-Za-z-]*[A-Za-z-][0-9A-Za-z-]*)"
    if not re.fullmatch(rf"v{number}\.{number}\.{number}(?:-{part}(?:\.{part})*)?", tag):
        raise ValueError(f"Ожидается тег вида v1.2.3 или v1.2.3-rc.1, получен {tag!r}")


def notes(tag, directory):
    path = next((directory / name for name in ("changelog.md", "CHANGELOG.md")
                 if (directory / name).is_file()), None)
    if not path:
        return ""

    version = r"v?" + re.escape(tag[1:])
    title = re.compile(rf"(?:\[{version}\]|{version})(?:\s|$)")
    lines = path.read_text(encoding="utf-8-sig").splitlines()
    start = None
    depth = 0
    for i, line in enumerate(lines):
        heading = re.match(r"^(#{1,6})\s+(.+)", line)
        if not heading:
            continue
        level = len(heading[1])
        if start is not None and level <= depth:
            return "\n".join(lines[start:i]).strip()
        if start is None and title.match(heading[2]):
            start, depth = i + 1, level
    return "\n".join(lines[start:]).strip() if start is not None else ""


def archive_name(tag, system, arch):
    suffix = "zip" if system == "windows" else "tar.gz"
    return f"Doctor-{tag}-{system}-{arch}.{suffix}"


def check_assets(tag, directory):
    expected = {f"Doctor-{tag}-macos-universal.dmg", "PKGBUILD", "official.wasm"}
    expected.update({
        f"Doctor-Desktop-{tag}-linux-amd64.run",
        f"Doctor-Desktop-{tag}-windows-amd64-setup.exe",
        f"Doctor-Desktop-{tag}-macos-universal.dmg",
    })
    for arch in ("amd64", "arm64"):
        expected.add(f"Doctor-{tag}-linux-{arch}.run")
        expected.add(f"Doctor-{tag}-windows-{arch}-setup.exe")
        for variant in ("doctor", "doctor-minimal"):
            for system in ("linux", "windows", "darwin"):
                expected.add(archive_name(tag, system, arch))
                suffix = ".exe" if system == "windows" else ""
                expected.add(f"{variant}-{system}-{arch}{suffix}")

    actual = {f.name for f in directory.iterdir() if f.is_file() and f.stat().st_size}
    if expected != actual:
        raise ValueError(f"Нет файлов {expected - actual}, лишние файлы {actual - expected}")


if __name__ == "__main__":
    version = sys.argv[1]
    validate(version)
    if len(sys.argv) > 2:
        check_assets(version, Path(sys.argv[2]))
    print(notes(version, Path.cwd()))
