#!/bin/bash
# Build one private, ad hoc signed macOS app from a prepared checkout.
set -euo pipefail
if [[ $# != 1 || $1 != *.app ]]; then
  echo "Run bash scripts/desktop.sh NEW_PATH.app" >&2
  exit 1
fi
umask 077
export HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_ANALYTICS=1
export GOPROXY=off GONOPROXY=none GOWORK=off
. scripts/env.sh
python3 - "$1" "$cipher" <<'PY'
from pathlib import Path
import platform
import plistlib
import shutil
import subprocess
import sys
import tempfile

app = Path(sys.argv[1]).absolute()
cipher = Path(sys.argv[2]) / "lib"
if app.exists() or app.is_symlink():
    raise SystemExit("Choose a new application path")


def run(*args):
    subprocess.run(args, check=True)


def go_notices(resources):
    # Collect only local sources used by the desktop and helper builds.
    env = subprocess.check_output(["go", "env", "GOVERSION", "GOROOT"], text=True)
    version, root = env.splitlines()
    template = "{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}} {{.Dir}}{{end}}{{end}}"
    modules = subprocess.check_output(["go", "list", "-buildvcs=false", "-deps", "-f", template,
                                       "./cmd/desktop", "./cmd/memosatchel"], text=True)
    sources = [("Go runtime", version, root)]
    sources.extend(row.split(" ", 2) for row in sorted(set(modules.splitlines())) if row)
    with (resources / "Go-notices.txt").open("xb") as notices:
        for name, version, directory in sources:
            for doc in ("LICENSE", "NOTICE", "PATENTS"):
                path = Path(directory) / doc
                if doc == "LICENSE" or path.is_file():
                    notices.write(f"\n{name} {version} — {doc}\n\n".encode())
                    notices.write(path.read_bytes())


def relocate(exe, source, frameworks):
    # Only the helper's already verified libraries or the selected SQLCipher
    # may be loaded alongside the system frameworks.
    lines = subprocess.check_output(["/usr/bin/otool", "-L", exe], text=True)
    edits = []
    for line in lines.splitlines()[1:]:
        name = line.strip().split(" (compatibility version")[0]
        if name.startswith(("/System/Library/", "/usr/lib/")):
            continue
        dep = Path(name)
        if dep.parent != source or not (frameworks / dep.name).is_file():
            raise SystemExit("unexpected desktop dependency")
        edits += ["-change", name, "@loader_path/../Frameworks/" + dep.name]
    if not edits:
        raise SystemExit("missing native dependencies")
    run("/usr/bin/install_name_tool", *edits, exe)
    run("/usr/bin/codesign", "--force", "--sign", "-", exe)


with tempfile.TemporaryDirectory(prefix="ms-build-") as tmp:
    stage = Path(tmp)
    package = stage / "cli"
    # Build both entry points from this checkout, never a stale bin/ helper.
    (stage / "bin").mkdir()
    run("go", "build", "-trimpath", "-o", stage / "bin/memosatchel", "./cmd/memosatchel")
    for doc in ("README.md", "THIRD_PARTY.md", "LICENSE"):
        shutil.copy(doc, stage)
    subprocess.run(["bash", Path("scripts/offline.sh").absolute(), package], cwd=stage, check=True)
    icons = stage / "AppIcon.iconset"
    icons.mkdir()
    run("swift", "-module-cache-path", stage / "cache", "scripts/desktop_icon.swift", icons)
    run("/usr/bin/iconutil", "-c", "icns", "-o", stage / "AppIcon.icns", icons)
    archive = stage / "vault.a"
    run("go", "build", "-trimpath", "-buildmode=c-archive", "-o", archive, "./cmd/desktop")
    executable = stage / "MemoSatchel"
    # Match the build Mac. Native dependencies may require its macOS version.
    version = ".".join(platform.mac_ver()[0].split(".")[:2])
    target = f"{platform.machine()}-apple-macosx{version}"
    run("swiftc", "-O", "-target", target, "-module-cache-path", stage / "cache",
        "-import-objc-header", stage / "vault.h", *sorted(Path("desktop").glob("*.swift")),
        archive, "-L", cipher, "-lsqlcipher", "-lresolv", "-framework", "CoreFoundation",
        "-framework", "Security", "-o", executable)

    app.mkdir()
    contents = app / "Contents"
    contents.mkdir()
    frameworks = contents / "Frameworks"
    resources = contents / "Resources"
    helper = contents / "Helpers/memosatchel"
    main = contents / "MacOS/MemoSatchel"
    for folder in (frameworks, resources, helper.parent, main.parent):
        folder.mkdir()
    for path in package.glob("*.dylib"):
        shutil.copy(path, frameworks)
    for path in package.iterdir():
        if path.suffix == ".md" or path.name == "LICENSE" or path.name.endswith("-LICENSE.txt"):
            shutil.copy(path, resources)
    shutil.copy(stage / "AppIcon.icns", resources)
    shutil.copy("web/hero.webp", resources)
    go_notices(resources)
    shutil.copy(package / "memosatchel", helper)
    shutil.copy(executable, main)
    relocate(helper, Path("@loader_path"), frameworks)
    relocate(main, cipher, frameworks)
    with (contents / "Info.plist").open("xb") as f:
        plistlib.dump({
            "CFBundleIdentifier": "com.memosatchel.desktop",
            "CFBundlePackageType": "APPL",
            "CFBundleExecutable": "MemoSatchel",
            "CFBundleName": "MemoSatchel",
            "CFBundleIconFile": "AppIcon.icns",
            "CFBundleShortVersionString": "0.1.0",
            "CFBundleVersion": "1",
            "LSMinimumSystemVersion": version,
            "NSHighResolutionCapable": True,
        }, f)
    run("/usr/bin/codesign", "--force", "--sign", "-", app)
    run("/usr/bin/codesign", "--verify", "--strict", "--deep", app)
    print("Private desktop build complete. This local signature has no publisher identity.")
PY
