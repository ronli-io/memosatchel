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
docs/PILOT.md docs/pilot/PARTICIPANT.md docs/pilot/TASKS.md docs/pilot/REHEARSAL.md
docs/READINESS.md docs/LINUX.md docs/LEDGER.md docs/adr/0004-remote-boundary.md docs/adr/0005-remote-consent.md docs/adr/0006-capture-pause.md docs/adr/0007-historical-notes.md docs/adr/0008-note-checkpoints.md docs/adr/0009-private-archives.md docs/adr/0010-conflict-review.md docs/adr/0011-local-recall.md docs/adr/0012-grant-postings.md docs/adr/0013-owner-restart.md docs/adr/0014-ranked-posting-checks.md docs/adr/0015-linux-keyring.md docs/ARCHIVES.md docs/NOTES.md docs/BENCHMARK.md
docs/DEVICES.md docs/adr/0017-device-stdio.md docs/DESKTOP.md docs/adr/0016-native-owner.md scripts/desktop.sh scripts/desktop_test.sh scripts/desktop_icon.swift
scripts/linux.Dockerfile scripts/linux_test.sh scripts/linux_context.sh scripts/linux_context_test.sh scripts/linux_keyring_test.sh
scripts/compare_bench.py scripts/test_compare_bench.py .github/workflows/checks.yml""".split()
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


def pilot_table(title):
    """Read one public, synthetic rehearsal table. Never read study records."""
    path = root / "docs/pilot/REHEARSAL.md"
    if not path.is_file():
        raise SystemExit("Missing synthetic pilot rehearsal")
    section = path.read_text(encoding="utf-8").partition("## " + title + "\n")[2].split("\n## ")[0]
    rows = [line.strip("|").split("|") for line in section.splitlines() if line.startswith("|")]
    return [[cell.strip() for cell in row] for row in rows[2:]]


# The facilitator shuffles three copies of each sequence, after approval.
deck = pilot_table("Assignment slips")
if len(deck) != 4 or sorted(deck) != sorted([
    [first + " " + project, second + " " + other, "3"]
    for first, second in [("Usual", "Vault"), ("Vault", "Usual")]
    for project, other in [("Orchard", "Harbor"), ("Harbor", "Orchard")]
]):
    raise SystemExit("Unbalanced synthetic pilot assignment deck")

# Exercise the documented decision rules on complete, invented cohort totals.
examples = pilot_table("Synthetic decisions")
if len(examples) < 5:
    raise SystemExit("Missing synthetic pilot boundary cases")
seen = set()
for row in examples:
    if len(row) != 6 or not all(cell.isdecimal() for cell in row[:5]):
        raise SystemExit("Invalid synthetic pilot row")
    first, repeat, usual, vault, disclosures = map(int, row[:5])
    if max(first, repeat) > 12 or not (0 < usual <= 600 and 0 < vault <= 600):
        raise SystemExit("Out of range synthetic pilot totals")
    if disclosures:
        outcome = "Stop"
    elif first < 9:
        outcome = "Setup"
    elif repeat < 6:
        outcome = "Reuse"
    elif 2 * vault > usual:
        outcome = "Timing"
    else:
        outcome = "Targets met"
    if row[-1] != outcome:
        raise SystemExit("Incorrect synthetic pilot decision")
    seen.add(outcome)
if len(seen) != 5:
    raise SystemExit("Incomplete synthetic pilot decision coverage")
print("Synthetic pilot assignment and threshold examples passed.")
