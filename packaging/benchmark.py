"""Замер первого и повторного чтения каталога Doctor на Linux."""

import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
from time import monotonic


def measure(binary, image, count):
    data = image.read_bytes()
    marker = b"bench.check0000"
    if data.count(marker) != 1:
        raise ValueError(f"В {image} отсутствует уникальный идентификатор")
    with tempfile.TemporaryDirectory() as work:
        checks = Path(work) / "checks"
        checks.mkdir()
        expected = [f"bench.check{i:04}" for i in range(count)]
        for name in expected:
            (checks / f"{name}.wasm").write_bytes(data.replace(marker, name.encode()))
        env = dict(os.environ, DOCTOR_CHECKS=str(checks), XDG_CONFIG_HOME=work,
                   XDG_CACHE_HOME=work)
        times = []
        for _ in range(2):
            start = monotonic()
            out = subprocess.check_output([binary, "list", "--json"], env=env)
            times.append(monotonic() - start)
            result = json.loads(out)
            if result["errors"] or [m["id"] for m in result["modules"]] != expected:
                raise RuntimeError(result["errors"][:2])
        print(f"{image.name}\t{len(data)}\t{count}\t{times[0]:.3f}\t{times[1]:.3f}", flush=True)


if __name__ == "__main__":
    print("Образ\tБайты\tМодули\tПервый запуск, с\tПовтор, с")
    for image in sys.argv[2:]:
        for count in (10, 50, 100, 500):
            measure(sys.argv[1], Path(image), count)
