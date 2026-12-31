#!/bin/bash
# Build a private relocatable macOS directory. No network or package manager.
set -euo pipefail
if [[ $# != 1 || ! -x bin/memosatchel ]]; then
  echo "Build bin/memosatchel first, then run bash scripts/offline.sh NEW_DIRECTORY" >&2
  exit 1
fi
umask 077
python3 - "$1" <<'PY'
import hashlib
from pathlib import Path
import re
import shutil
import subprocess
import sys

dest = Path(sys.argv[1]).absolute()
dest.mkdir(mode=0o700)
allowed = re.compile(r"/(?:opt/homebrew|usr/local)/opt/(sqlcipher|sqlite|openssl@[0-9]+)/lib/(libsqlcipher|libsqlite3|libcrypto)(?:\.[0-9]+)*\.dylib")
system = ("/System/Library/", "/usr/lib/")
copies = {}


def dependencies(path):
    lines = subprocess.check_output(["/usr/bin/otool", "-L", path], text=True).splitlines()
    return [line.strip().split(" (compatibility version")[0] for line in lines[1:]]


def bundle(source):
    target = dest / source.name
    if source in copies:
        return target
    if target.exists():
        raise SystemExit("conflicting native library names")
    copies[source] = target
    shutil.copyfile(source, target)
    target.chmod(0o700)
    edits = []
    if source.suffix == ".dylib":
        edits += ["-id", "@loader_path/" + source.name]
    for name in dependencies(source):
        if name.startswith(system) or name == str(source):
            continue
        match = allowed.fullmatch(name)
        if not match:
            raise SystemExit("unexpected Mach-O dependency")
        dep = Path(name)
        if match[2] in ("libsqlcipher", "libcrypto"):
            shutil.copyfile(dep.parent.parent / "LICENSE.txt", dest / (match[2] + "-LICENSE.txt"))
        local = bundle(dep)
        edits += ["-change", name, "@loader_path/" + local.name]
    if edits:
        subprocess.run(["/usr/bin/install_name_tool", *edits, target], check=True)
    subprocess.run(["/usr/bin/codesign", "--force", "--sign", "-", target], check=True)
    return target


bundle(Path("bin/memosatchel"))
if not any(p.name.startswith("libsqlcipher.") for p in copies):
    raise SystemExit("missing SQLCipher dependency")
local = {"@loader_path/" + p.name for p in copies}
for target in copies.values():
    subprocess.run(["/usr/bin/codesign", "--verify", "--strict", target], check=True)
    for name in dependencies(target):
        if not name.startswith(system) and name not in local:
            raise SystemExit("unresolved native dependency")
for doc in ("README.md", "THIRD_PARTY.md", "LICENSE"):
    shutil.copyfile(doc, dest / doc)
files = sorted(dest.iterdir())
with (dest / "SHA256SUMS").open("x", encoding="ascii") as sums:
    for file in files:
        digest = hashlib.sha256(file.read_bytes()).hexdigest()
        print(f"{digest}  {file.name}", file=sums)
print("Private local package complete. Keep the entire directory together.")
PY
