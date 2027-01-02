# Portable project context

For any coding assistant that can read files. Load this explicitly when your tool does not auto-discover repository instructions. Follow AGENTS.md. This file is a navigation aid and does not duplicate product policy.

## Mental model

An owner controls a vault. A connection authenticates a recipient. A space groups records. A proposal has no read authority. Approval creates a current revision. A grant permits one recipient to retrieve approved wording for a particular revision. A correction invalidates prior grants. Deletion removes content from every derived index. A copied brief leaves owner control.

## Where to look

| Need | Read |
| --- | --- |
| Encrypted device handoff | docs/DEVICES.md, docs/adr/0017-device-stdio.md and internal/device |
| Native owner window and human checks | docs/DESKTOP.md and docs/adr/0016-native-owner.md |
| Offline product page and real synthetic handoff | index.html, web/, README.md and Try MemoSatchel.command |
| Current state, commands and next task | docs/STATUS.md and docs/PLAN.md |
| Product rules and tool schema | docs/PRD.md sections 4–6 and 9 |
| Speed and delivery evidence | docs/PRD.md sections 7–8 |
| Security or publishing | SECURITY.md, docs/THREAT_MODEL.md and docs/TRANSPARENCY.md |
| Design tradeoffs | docs/adr/0001-local-first.md |
| Initial implementation | CODEX_START_HERE.md |

## Handoff format

Record the milestone, last verified case, affected paths, commands with outcomes, unresolved risks, independent review state and one precise next action in docs/STATUS.md. Use stable IDs from docs/PLAN.md. Never rely on previous chat history. Keep secrets, machine-specific paths and private reasoning out of the repository.

## Implemented slice

Read [ADR 0002](docs/adr/0002-runtime.md) and [the evidence matrix](docs/STATUS.md). Follow a request through internal/mcp, internal/app/socket.go and the vault transaction methods. SQLCipher schema lives in internal/storage. The terminal and Keychain adapter are in internal/owner. Start with `. scripts/env.sh` on macOS. CODEX_START_HERE.md and the bundled handoff describe the original assignment. See [ADR 0003](docs/adr/0003-local-alpha.md) for the M2 schema, recovery boundaries and local policy. Check docs/STATUS.md for next work.

For M3 follow [ADR 0004](docs/adr/0004-remote-boundary.md) through internal/remote, internal/domain/remote.go, internal/app/binding.go and internal/mcp/http.go. The [offline timeline](docs/LEDGER.md) lives in internal/ledger. Keep M3-06 separate from synthetic evidence.

For M4-01 read [ADR 0006](docs/adr/0006-capture-pause.md). Check internal/app/migrate.go for schema 3, internal/domain/policy.go for capture permissions and internal/owner for confirmation. The first successful upgrade resets local automatic capture. See [recovery precautions](docs/RECOVERY.md).

For M4-02 see [ADR 0007](docs/adr/0007-historical-notes.md) and [the fixture guide](docs/NOTES.md). Follow internal/owner/notes.go through internal/domain/notes.go and internal/app/notes.go. Schema 4 source mappings are vault-local and excluded from portable snapshots.

M4-03 uses [ADR 0008](docs/adr/0008-note-checkpoints.md). Follow internal/domain/rescan.go, internal/app/notes.go and internal/app/checkpoint.go for the schema 5 rescan policy. Checkpoints describe confirmed writes only.

For M4-04 see [ADR 0009](docs/adr/0009-private-archives.md). Follow internal/owner/archive.go, internal/app/archive.go and internal/app/archive_remove.go for schema 6, owner confirmation, retention and evidence removal. Preserve separation from portable backups and model tools.

For M4-05 see [ADR 0010](docs/adr/0010-conflict-review.md), internal/app/conflict.go, undo.go and internal/owner/conflict.go. Schema 7 decisions leave source cursors intact. Preserve TestUndoUnsupported when changing archive links or revision history.

For M4-06 see [ADR 0011](docs/adr/0011-local-recall.md), internal/app/search.go, recall.go and internal/domain/concepts.go. Compare TestRetrieval100 with TestHybridScope and TestHybridPriority. Benchmark hybrid calls are a subset of recall. Keep all searches behind the same live authorization checks.

For M4-07 read [the draft protocol](docs/PILOT.md) and [offline rehearsal](docs/pilot/REHEARSAL.md). TestPilotCards exercises the printed fixtures through SQLCipher. Keep recruitment closed pending human review. Never put participant data, withdrawal codes or completed forms in the workspace.

Read [ADR 0012](docs/adr/0012-grant-postings.md) for schema 8. Keep grant writes in internal/app/review.go, migration in migrate.go and benchmark seeding in fixture.go aligned. Run TestPosting, TestCommonTermLiveRanking and TestRepeatedRecall after changing lookup behavior.

The [schema 8 benchmark](docs/BENCHMARK.md#schema-8-upgrade-rehearsal) uses test-only reconstructed fixtures in internal/app/upgrade_*_test.go. Repeat with one iteration per trial. Report sampled logical file peaks separately from physical disk requirements. Never point test code at an owner vault.

For capacity failures read [recovery](docs/RECOVERY.md#storage-full-during-unlock) and [the controlled test](docs/BENCHMARK.md#capacity-failure-and-retry). Keep the page limit in test code only. Verify the legacy file before any normal unlock can rebuild its indexes.

For abrupt exits see [ADR 0013](docs/adr/0013-owner-restart.md) and [the interruption rehearsal](docs/BENCHMARK.md#interrupted-upgrade). Use synthetic subprocess fixtures only. Keep database recovery distinct from listener ownership and explicit unlock.

For M2-10 and M3-06 offline coverage see [Linux isolation and hosted clipboard checks](docs/OFFLINE.md#isolated-linux-checks). The Linux script consumes committed HEAD. Do not use personal pasteboards or host disks for fault tests. Track external evidence in the [readiness checklist](docs/READINESS.md).

For recall profiling use the [mixed vault benchmark](internal/measure/README.md#mixed-vault-profile) and the [end-to-end query breakdown](docs/BENCHMARK.md#recall-by-query-class). Keep the synthetic validator aligned with the SDK's json.Number decoding and server identity metadata. Run the real CLI after changing either. Discard any trial with errors.

For a single benchmark use [single-run validation](docs/BENCHMARK.md#single-run-validation). Preserve raw CLI stdout separately from the summary. The proposal ID check is specific to the pinned Go fixture. Recheck it on toolchain upgrades.

For common recall read [ADR 0014](docs/adr/0014-ranked-posting-checks.md). Preserve full-page agreement, the sixth row, the strict retry and the final expiry check. Compare [healthy and stale costs](internal/measure/README.md#stale-posting-cost). Run TestStaleLookahead, TestStaleLiteralThenExpansion, TestCommonOrderParity, TestCommonTermLiveRanking, TestPostingWrongReader and TestRankedRecallOrder.

For Linux variability use the [paired procedure](docs/OFFLINE.md#compare-two-search-implementations). It replaces search.go alone with a trusted ancestor version. Verify both reports via scripts/compare_bench.py. Keep the ordinary Linux job single-run and compare like storage media.

For late backup failures, run `go test -race -count=3 -run 'TestBackup|TestTransfer' ./internal/owner`. Inject errors through the per-call transfer creator only. Preserve the [completed identity and replacement safeguards](docs/RECOVERY.md#backup-could-not-be-finalized) and avoid reporting raw filesystem errors.

For [backup capacity checks](docs/LINUX.md#backup-capacity-checks), run the disposable Linux harness only. Require both TestBackupCapacity cases and the second empty-mount check. Keep filesystem errors scoped to the owner backup command and never print the underlying paths.

For M2-01 [CLI recovery](docs/LINUX.md#encrypted-cli-recovery), check the reopen stage for TestNativeHandoff/restore and all four refusal subtests. Require TestRecoveryMounts and two TestIndependentRecovery passes for the [fresh keyring stages](docs/LINUX.md#recovery-with-a-fresh-keyring). Keep recovery identities and CLI transcripts inside the disposable container.

For M2-09 run the [CLI rehearsal](docs/LINUX.md#owner-and-stdio-rehearsal) via the committed Linux harness. Check three explicit passes for TestNativeHandoff. Keep terminal transcripts, diagnostics and connection credentials out of logs. The host tests only cover the guard, parser and synthetic response checks.

For experimental Linux key storage read [ADR 0015](docs/adr/0015-linux-keyring.md) and [the isolated verification procedure](docs/LINUX.md). Keep the libsecret build explicitly tagged. Use the disconnected Docker harness only, never a personal bus or desktop session. The macOS Keychain opt-in remains separate.
