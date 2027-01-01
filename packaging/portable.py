"""Проверка изолированного профиля и одного набора WASM на реальных ОС."""
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile


def call(app, *args):
    result = subprocess.run([app, *args, '--json'], capture_output=True, timeout=90)
    assert result.returncode in (0, 1), (args, result.stderr[:300], result.stdout[:250])
    return json.loads(result.stdout)


def check(app, name):
    report = call(app, "check", name)
    rows = {r["id"]: r for r in report["results"]}
    row = rows[name]
    print(name, row["status"], flush=True)
    assert row["status"] in {"PASS", "INFO", "WARN", "FAIL", "CRITICAL"}, row["message"][:200]
    return row


def verify(app, profile):
    for locale, language in [("C", "en"), ("ru_RU.UTF-8", "ru")]:
        os.environ["LANG"] = os.environ["LC_ALL"] = locale
        profile.write_text(json.dumps({"language": language, "startup": "all"}), encoding="utf-8")
        data = call(app, "list")
        assert not data["errors"], data["errors"][:2]
        row = check(app, "storage.space")
        assert (row["name"] == "System partition") == (language == "en")
        assert 0 <= row["used_percent"] <= 100
    subprocess.run([app, "optimize", "startup"], input=b"y\n", check=True, stdout=subprocess.PIPE)
    assert json.loads(profile.read_bytes())["startup"] == "quick"
    subprocess.run([app, "rollback", "settings"], input=b"y\n", check=True, stdout=subprocess.PIPE)
    assert json.loads(profile.read_bytes())["startup"] == "all"
    assert len(call(app, "journal")) == 2
    check(app, "system.memory")
    if sys.platform in ("win32", "darwin"):
        check(app, "system.services")
        check(app, "system.journal")


def run(directory):
    dist = Path("dist").resolve()
    for key in ["APPDATA", "HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME"]:
        os.environ[key] = str(directory)
    os.environ["DOCTOR_CHECKS"] = str(directory / "Мои проверки")
    config = directory / "Library/Application Support" if sys.platform == "darwin" else directory
    config = config / "doctor"
    config.mkdir(parents=True)
    bundle = config / "official.bundle"
    shutil.copyfile(dist / "official.wasm", bundle)
    print(sys.platform, hashlib.sha256(bundle.read_bytes()).hexdigest(), flush=True)
    source = dist / sys.argv[1]
    app = directory / ("Диагностика ПК" + source.suffix)
    shutil.copy2(source, app)
    app.chmod(0o755)
    verify(app, config / "config.json")


if __name__ == "__main__":
    with tempfile.TemporaryDirectory(prefix="Doctor проверка ") as folder:
        run(Path(folder))
