#!/bin/bash
# Exercise a moved app and its stdio helper without opening the GUI or Keychain.
set -euo pipefail
python3 - <<'PY'
from pathlib import Path
import subprocess
import tempfile

with tempfile.TemporaryDirectory(prefix="ms-desktop-") as tmp:
    root = Path(tmp)
    bundle = root / "MemoSatchel.app"
    build = ["bash", "scripts/desktop.sh", bundle]
    subprocess.run(build, check=True)
    if subprocess.run(build, stderr=subprocess.DEVNULL).returncode == 0:
        raise SystemExit("existing app must not be overwritten")
    install = root / "Private Applications"
    install.mkdir()
    app = bundle.rename(install / bundle.name)
    env = {"HOME": tmp, "TMPDIR": tmp, "PATH": "/usr/bin:/bin"}
    subprocess.run(["codesign", "--verify", "--strict", "--deep", app], check=True, env=env)
    for path in ("MacOS/MemoSatchel", "Helpers/memosatchel"):
        exe = app / "Contents" / path
        libs = subprocess.check_output(["otool", "-L", exe], text=True)
        if "@loader_path/../Frameworks/libsqlcipher." not in libs:
            raise SystemExit("missing bundled SQLCipher")
        if "/opt/homebrew/" in libs or "/usr/local/" in libs:
            raise SystemExit("non-relocatable app")
    for path in ("LICENSE", "THIRD_PARTY.md", "libsqlcipher-LICENSE.txt", "libcrypto-LICENSE.txt",
                 "AppIcon.icns", "hero.webp"):
        if not (app / "Contents/Resources" / path).stat().st_size:
            raise SystemExit("missing resource")
    notices = (app / "Contents/Resources/Go-notices.txt").read_text(encoding="utf-8")
    for dep in ("Go runtime", "github.com/modelcontextprotocol/go-sdk", "github.com/mattn/go-sqlite3"):
        if dep not in notices:
            raise SystemExit("missing Go notice")
    for path, command, marker in (
        ("MacOS/MemoSatchel", "--self-test", b"Desktop self-test passed"),
        ("Helpers/memosatchel", "history", b"Synthetic"),
    ):
        result = subprocess.run([app / "Contents" / path, command], cwd=tmp, env=env,
                                timeout=60, capture_output=True, check=True)
        if marker not in result.stdout:
            raise SystemExit("missing synthetic check result")
    if list(root.glob("memosatchel-demo-*")):
        raise SystemExit("temporary vault left by self-test")
    print("Relocated desktop and helper passed synthetic checks.")
PY
