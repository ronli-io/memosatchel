"""Offline checks for the documentation baseline. Run with Python 3.10+."""
import json
import re
from pathlib import Path

root = Path(__file__).resolve().parents[1]
required = """README.md LICENSE AGENTS.md LLM.md CLAUDE.md GEMINI.md
CODEX_START_HERE.md docs/STATUS.md docs/PLAN.md docs/PRD.md SECURITY.md
CONTRIBUTING.md GOVERNANCE.md CODE_OF_CONDUCT.md CHANGELOG.md
docs/THREAT_MODEL.md docs/TRANSPARENCY.md docs/adr/0001-local-first.md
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
