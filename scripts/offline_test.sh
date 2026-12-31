#!/bin/bash
# Run from the checkout root after building bin/memosatchel.
set -euo pipefail
python3 - <<'PY'
import os
from pathlib import Path
import subprocess
import tempfile

with tempfile.TemporaryDirectory(prefix="ms-offline-") as tmp:
    source = Path(tmp) / "package"
    cmd = ["bash", "scripts/offline.sh", source]
    subprocess.run(cmd, check=True)
    if subprocess.run(cmd, stderr=subprocess.DEVNULL).returncode == 0:
        raise SystemExit("overwriting an existing package must fail")
    relocated = source.rename(Path(tmp) / "Clean install")
    env = {"HOME": tmp, "PATH": "/usr/bin:/bin"}
    subprocess.run(["shasum", "-a", "256", "-c", "SHA256SUMS"],
                   cwd=relocated, env=env, check=True)
    result = subprocess.run([relocated / "memosatchel", "history"],
                            cwd=tmp, env=env, check=True, capture_output=True)
    if b"Synthetic" not in result.stdout or result.stderr:
        raise SystemExit("invalid offline history")
    ledger = Path(tmp) / "ledger"
    for command in ("rehearse", "verify"):
        subprocess.run([relocated / "memosatchel", command, ledger],
                       cwd=tmp, env=env, check=True)
    print("Relocated package passed history and signed rehearsal checks.")
PY
