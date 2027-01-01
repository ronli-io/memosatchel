"""Offline checks for the documentation baseline. Run with Python 3.10+."""
import json
import re
from pathlib import Path

root = Path(__file__).resolve().parents[1]
required = """README.md LICENSE AGENTS.md LLM.md CLAUDE.md GEMINI.md
CODEX_START_HERE.md docs/STATUS.md docs/PLAN.md docs/PRD.md SECURITY.md
CONTRIBUTING.md GOVERNANCE.md CODE_OF_CONDUCT.md CHANGELOG.md
docs/THREAT_MODEL.md docs/TRANSPARENCY.md docs/adr/0001-local-first.md
THIRD_PARTY.md docs/RECOVERY.md docs/OWNER.md docs/OFFLINE.md docs/adr/0003-local-alpha.md
docs/LEDGER.md docs/adr/0004-remote-boundary.md docs/adr/0005-remote-consent.md docs/adr/0006-capture-pause.md docs/adr/0007-historical-notes.md docs/adr/0008-note-checkpoints.md docs/adr/0009-private-archives.md docs/adr/0010-conflict-review.md docs/adr/0011-local-recall.md docs/ARCHIVES.md docs/NOTES.md docs/BENCHMARK.md
.github/workflows/checks.yml""".split()
for name in required:
    path = root / name
    if not path.is_file() or not path.stat().st_size:
        raise SystemExit(f"Missing or empty file: {name}")
for name in required:
    if not name.endswith(".md"):
        continue
    path = root / name
    body = path.read_text(encoding="utf-8")
    for target in re.findall(r"\]\(([^)]+)\)", body):
        if target.startswith(("https://", "http://", "#", "mailto:")):
            continue
        dest = (path.parent / target.split("#")[0]).resolve()
        if not dest.is_relative_to(root) or not dest.exists():
            raise SystemExit(f"Broken local link in {name}: {target}")
    for sample in re.findall(r"~~~json\n(.*?)\n~~~", body, re.S):
        json.loads(sample)
print("Baseline files, local Markdown links and PRD JSON examples passed.")

if (root / ".git").exists():
    import subprocess

    tracked = subprocess.check_output(["git", "ls-files", "-z"], cwd=root)
    if any(p.endswith((b".token", b"vault.id", b"vault.sock", b".db", b".key", b".age", b".agekey", b".mstranscript", b".msnotes", b".memosatchel.json"))
           for p in tracked.split(b"\0")):
        raise SystemExit("Tracked vault material detected")
    for name in ("A.token", "vault.id", "vault.sock", "vault.db", "test.age", "test.agekey", "test.mstranscript", "test.msnotes", "test.memosatchel.json"):
        subprocess.run(["git", "check-ignore", "-q", "testvault/" + name],
                       cwd=root, check=True)
