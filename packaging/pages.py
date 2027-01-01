"""Подставить версию, ссылки и каталог проверок в статический сайт Doctor."""

import json
from pathlib import Path
import re
import sys


def stable_version(release):
    version = release["tag_name"]
    if release["draft"] or release["prerelease"] or not re.fullmatch(r"v\d+\.\d+\.\d+", version):
        raise ValueError("Для сайта нужен стабильный выпуск")
    files = {f["name"] for f in release["assets"] if f["size"] > 0}
    expected = {f"Doctor-{version}-macos-universal.dmg", "SHA256SUMS"}
    for arch in ("amd64", "arm64"):
        expected.add(f"Doctor-{version}-linux-{arch}.run")
        expected.add(f"Doctor-{version}-windows-{arch}-setup.exe")
    if expected - files:
        raise ValueError(f"В выпуске отсутствуют файлы {expected - files}")
    return version


def catalog(data):
    if data["errors"]:
        raise ValueError("Не удалось прочитать список проверок")
    rows = []
    for m in data["modules"]:
        if m.get("builtin"):
            en = m.get("translations", {}).get("en", {}).get("name", m["name"])
            rows.append([m["id"], m["name"], en, m["category"], ",".join(m.get("platforms", []))])
    demo = {"cpu.usage", "system.memory", "storage.mounts", "hardware.sensors",
            "network.interfaces", "system.services"}
    ids = {row[0] for row in rows}
    if not demo <= ids or len(ids) != len(rows):
        raise ValueError("Проверьте состав встроенных модулей и демонстрации")
    return sorted(rows)


def build(directory, release, data):
    version = stable_version(release)
    rows = catalog(data)
    html = directory / "index.html"
    text = re.sub(r"v\d+\.\d+\.\d+", version, html.read_text())
    desktop = {f"Doctor-Desktop-{version}-{suffix}" for suffix in (
        "macos-universal.dmg", "linux-amd64.run", "windows-amd64-setup.exe")}
    if not desktop <= {f["name"] for f in release["assets"] if f["size"] > 0}:
        text = text.replace('id="edition"', 'id="edition" hidden')
    count = len(rows)
    text = re.sub(r"\d+ built-in checks", f"{count} built-in checks", text)
    text = re.sub(r"\d+ проверок системы", f"{count} проверок системы", text)
    ending = count % 10 if count % 100 not in range(11, 15) else 0
    noun = "встроенная проверка" if ending == 1 else "встроенные проверки" if 2 <= ending <= 4 else "встроенных проверок"
    text = re.sub(r"\d+ встроенн[а-я]+ провер[а-я]+", f"{count} {noun}", text)
    html.write_text(text)
    lines = ["  " + json.dumps(row, ensure_ascii=False) for row in rows]
    (directory / "catalog.js").write_text("const checks = [\n" + ",\n".join(lines) + "\n];\n")
    print(f"Doctor {version} · проверок в каталоге — {len(rows)}")


if __name__ == "__main__":
    build(Path("site"), *(json.loads(Path(arg).read_text()) for arg in sys.argv[1:]))
