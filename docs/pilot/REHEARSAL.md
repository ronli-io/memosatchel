# Facilitator rehearsal

**Synthetic examples only. Enrollment is closed.** Never enter participant information in these files. Use the [protocol](../PILOT.md) for the human review gates and handling of missing results.

## Assignment slips

| First task | Second task | Copies |
| --- | --- | ---: |
| Usual Orchard | Vault Harbor | 3 |
| Usual Harbor | Vault Orchard | 3 |
| Vault Orchard | Usual Harbor | 3 |
| Vault Harbor | Usual Orchard | 3 |

For an offline drill, make 12 identical folded slips using these counts, shuffle thoroughly, then draw without replacement. Each method goes first six times. Each project appears six times with each method. Use a fresh shuffle for an approved study. Keep the second assignment hidden until the first attempt ends.

## Synthetic decisions

The numbers below are invented for checking arithmetic. Assume 12 consenting reports, complete paired times and no missing incident information. Columns show counts meeting the first and repeat targets, paired cohort medians in seconds, unauthorized disclosures and the first action to take. Review every missed target even when several apply. No row authorizes release.

| First | Repeat | Usual | Vault | Disclosures | Action |
| ---: | ---: | ---: | ---: | ---: | --- |
| 9 | 6 | 240 | 120 | 0 | Targets met |
| 8 | 6 | 240 | 120 | 0 | Setup |
| 9 | 5 | 240 | 120 | 0 | Reuse |
| 9 | 6 | 240 | 121 | 0 | Timing |
| 12 | 12 | 240 | 90 | 1 | Stop |
| 8 | 5 | 240 | 150 | 1 | Stop |

## Dry run

1. Run `python3 scripts/check_repo.py` at the repository root. It checks the four assignment sequences and these decision examples. The check has no study data input.
2. With the [project build environment](../../README.md) loaded, run `go test -count=1 -v -run '^TestPilotCards$' ./internal/app`. It compares both printed cards against the fixtures, creates a temporary encrypted vault and grants only the three allowed facts to each recipient. It checks exact recall and brief bytes, wrong project and private budget probes, then revocation and stale copy denial. It uses a memory buffer for the clipboard.
3. Practice [scoring](TASKS.md) locally. A first answer with the correct day and gate but no quantity has one missing fact. A correction at 300 seconds qualifies, one at 301 seconds does not. Three handoffs on one day count as one day. A timeout remains a failure. A disclosed budget stops the exercise even if the final answer is correct.
4. Rehearse withdrawal using an invented code on paper. Strike its scores, interview themes and contact entry before aggregating. Recompute eligible pairs and coverage. If fewer than 12 complete reports remain, mark the cohort assessment incomplete. An incident hold survives withdrawal without keeping identifying details. Destroy practice sheets.

These checks cannot establish provider compatibility, usability, participant consent or study results.
