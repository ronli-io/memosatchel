# Development handoff • 2027-01-02

## DEV-01 through DEV-03 • Cross-device handoff

The owner moved remote storage, retrieval and reviewed updates into phase one. [PR #23](https://github.com/ronli-io/memosatchel/pull/23) includes both the desktop and [device option](DEVICES.md). The remote vault is on a trusted owner machine. Use the existing SSH service only after human review. No listener, system settings or authorized key files are installed by the app. [ADR 0017](adr/0017-device-stdio.md) records the trade-offs. Keep automated classification, managed infrastructure and cloud-originated HTTPS connectors separate. The earlier local-only launch scope below is superseded.

Agents implemented remote manual-review enforcement and strict OpenSSH client configuration. Initial tests failed on missing APIs. An initial escalation for the SSH test was blocked by a temporary review usage limit. A later approved run passed. Independent review identified stale UI targets, undo cleanup, late responses after closing and a typed-client coverage gap. The fixes include generation checks and the same Exchange function in the desktop client and the encrypted fixture. Re-review found no code blocker.

Clean checkout 48fbc34 on macOS 27.3 arm64, Go 1.26.12, Swift 6.4.4, OpenSSH 10.6p1 and SQLCipher 4.22.0 passed repo and Python checks, lint, browser checks, vet, modules, formatting, full Go and race tests, both relocation checks, govulncheck and Gitleaks. Duplicate library and local signing warnings persist. Focused device tests passed three race runs. The synthetic SSH peer uses anonymous pipes. The first two-session exercise took 82 ms locally, including connections, proposals, recall, update, sharing and revocation. This is not a network latency measurement. Offscreen renders covered the remote profile and welcome screen.

Next require independent human review of the native and restricted-key boundaries. Follow [two-device acceptance](DEVICES.md#disconnect-and-test) on an isolated account before use. The tests do not prove server policy, real client support or availability when the host sleeps. No personal Keychain, external device, real assistant or deployment was used.

## DESK-01 through DESK-03 • Local macOS first release

PR #22 merged at 4753d8f and [main CI](https://github.com/ronli-io/memosatchel/actions/runs/53294181225) passed. Branch feat/local-desktop adds a [native Mac owner app](DESKTOP.md) and private source build. The public repository uses AGPLv3. Keep the owner interface open for independent human review under [governance](../GOVERNANCE.md) and [ADR 0016](adr/0016-native-owner.md). The first launch is local. Keep hosted access, managed evaluation and live pilot work in phase two.

Separate agents implemented the owner page query and bundle scripts. Initial tests lacked the new symbols and package inputs. Empty vault creation already seeds Inventory, so duplicate setup caused a conflict. Command Line Tools lacked the SwiftUI state macro, resolved with a property-wrapper type alias. The sandbox blocked icon assembly and module cache writes. Standard macOS tooling outside the sandbox succeeded. Independent review caught a long query ending practice, invisible grant characters, missing unsupported evidence, inconsistent setup paths and potential stale helpers. Added tests, validated input, restored pruning and warnings, displayed the active path and built both executables together. Follow-up review found no remaining code blocker.

Clean checkout 34e92d0 on macOS 27.3 arm64, Swift 6.4.4, Go 1.26.12 and SQLCipher 4.22.0 passed repository checks, 13 Python tests, Chromium and WebKit offline checks, workflow and shell lint, module verification, formatting, vet, Go and race suites, original launcher, both relocation tests, govulncheck and Gitleaks. Duplicate library and ad hoc signing warnings persist. Three focused race runs passed with synthetic keys including saved-session restart and scoped socket access. See [owner benchmark](BENCHMARK.md#desktop-owner-search). Offscreen synthetic renders covered welcome, memory list, sharing and inbox. These do not establish interactive or assistive technology behavior.

Next complete [manual checks](DESKTOP.md#before-anyone-relies-on-this) on the reviewed build. No personal Keychain or clipboard opt-in, external model, publisher signing, deployment or distribution. Keep [readiness gates](READINESS.md) open. Rebuild the app after any source change, including fixes requested by the reviewer.

## HOME-01 and HOME-02 • Product introduction

PR #21 merged at 7b5ff19 and main checks passed. Branch feat/product-home adds a responsive [offline introduction](../index.html) and a [real encrypted test launcher](../README.md#try-memosatchel). Keep the web directory next to index.html. The illustration is generated artwork encoded as WebP. The page has no bridge to the owner console. No server, deployment or vault change.

Separate agents implemented launcher and static tests. The missing index failed the initial checks. Independent review found no blocker. Moved lock controls into the owner view and added the executable launcher to macOS CI following review. Local socket tests required running outside the sandbox. ShellCheck requires -x to follow scripts/env.sh. The default WebKit revision was missing, so the offline Playwright 1.63.0 run selected installed WebKit 26.6 explicitly.

Clean checkout 26e62d0 on macOS 27.3 arm64 with Go 1.26.12 and SQLCipher 4.22.0 passed repository checks, 13 Python tests, workflow and shell lint, launcher, module checks, formatting, vet, Go and race suites, package relocation, govulncheck and Gitleaks. Duplicate library and ad hoc signing warnings persist. Chromium 153.0.8010.12 and WebKit 26.6 passed offline checks at widths 320, 390, 820 and 1440. To repeat, open the local page, check for overflow and external requests, use Enter to share, lock, unlock, revoke and reset, then check local setup and FAQ navigation.

Next try Finder launch on a separate prepared Mac. The script ran directly here. No personal Keychain, clipboard opt-in, live provider, physical storage or deployment tests. Keep [readiness gates](READINESS.md) open.

## M2-01 and M2-08 • Late backup failures

PR #20 merged at c600d97 and [post-merge checks](https://github.com/ronli-io/memosatchel/actions/runs/53247199336) passed. Branch fix/backup-finalization adds [owner guidance](RECOVERY.md#backup-could-not-be-finalized) for failed sync, close and output verification. A completed identity may remain when archive finalization fails. Use two fresh paths. Transfer cleanup checks file identity without following a replacement symlink. Checking and removing are separate operations, so use private trusted directories. No format, authorization or MCP changes.

Agents wrote fault and replacement cases. The lead verified the initial failures and reran both suites. Four cases reproduced removal of unrelated replacements. The retry fixture initially lacked mode 0700 and correctly failed vault creation. Independent review found that an identity replaced during archive sync could still report success. The added regression failed before the final recheck and passed afterward. Review found no remaining blocker.

Clean checkout 4026434 on macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0 passed repository checks, ten Python tests, shell and workflow lint, modules, formatting, vet, normal and race suites, offline relocation, govulncheck and Gitleaks. Focused tests passed three race runs including encrypted retry and restored history equality. Duplicate linker and local signing warnings persisted. No personal Keychain, clipboard opt-in or deployment.

Next verify late I/O errors and interrupted backups on disposable hardware under the [readiness gates](READINESS.md). These tests inject errors deterministically. They cannot establish crash durability or atomicity across filesystems.

## M2-01 and M2-08 • Backup capacity failures

PR #19 merged at 887273d and [main CI](https://github.com/ronli-io/memosatchel/actions/runs/53244547890) passed. Branch fix/backup-capacity gives owners [specific retry guidance](RECOVERY.md#storage-full-during-backup) on typed ENOSPC and EDQUOT errors. Only the owner backup command maps these errors. The storage format, authorization and MCP surface are unchanged.

The [isolated run at c672cca](https://github.com/ronli-io/memosatchel/actions/runs/53246389988/job/164893320940) passed both [capacity cases](LINUX.md#backup-capacity-checks) and empty mount checks before and after. The retry restored a synthetic record in both cases. Eight-worker recall p50 was 7.279 ms and p99 was 11.046 ms with zero errors on hosted tmpfs. No reference SSD inference.

Agents implemented the mount guard and writer failure tests. Missing helpers initially failed compilation. Independent review identified inconsistent directory errors and late failure limitations. The regression test failed for a missing identity directory before the fix. Final tests also check the restored wording. Review found no remaining blocker. Clean checkout c672cca passed repository checks, ten Python tests, script and workflow lint, module checks, formatting, vet, normal and race tests, package relocation, govulncheck and Gitleaks on macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0. Duplicate linker and ad hoc signing warnings persisted. No personal Keychain, clipboard opt-in or deployment.

Late archive sync and close failures are covered separately above. A completed identity can remain after these failures. The kernel rehearsal tests write failures only and quotas use synthetic errors. Keep [physical storage, desktop and review gates](READINESS.md) open.

## M2-01 • Recovery with a fresh Linux keyring

PR #18 merged at 4d37df5 and [main checks](https://github.com/ronli-io/memosatchel/actions/runs/53239313411) passed. The [Linux run at d96f0af](https://github.com/ronli-io/memosatchel/actions/runs/53242229995/job/164879987939) on test/independent-recovery passed TestRecoveryMounts and both [fresh keyring stages](LINUX.md#recovery-with-a-fresh-keyring). The source vault denied unlock under the second keyring. The intact pair restored into a fresh vault, which reopened after another daemon restart while the archive and identity paths both denied access. Reader B saw only its new grant. Eight-worker recall p50 was 7.546 ms and p99 11.956 ms with zero errors on hosted tmpfs. Reference hardware remains unverified.

Agents implemented separate mount and session guards in cmd/memosatchel. Missing helpers initially failed compilation and the old stage guard rejected both new stages. Independent review found no blocker. A clean checkout on macOS 27.3 arm64 with Go 1.26.12 and SQLCipher 4.22.0 passed repository checks, ten Python tests, script and workflow lint, modules, formatting, vet, normal and race tests, relocation, govulncheck and Gitleaks. Duplicate linker and ad hoc signing warnings persisted. No runtime changes, personal key store or clipboard opt-in, or deployment.

Next verify independent physical storage and desktop login on an approved disposable account after human review. The two keyrings use distinct temporary homes under one Unix user, who can change permissions. The archive and identity now use separate tmpfs mounts on the same host. Keep the [remaining gates](READINESS.md) open.

## M2-01 • Linux CLI backup and restore

PR #17 merged at 1fdd502. [Post-merge checks](https://github.com/ronli-io/memosatchel/actions/runs/53196053904) passed after the PR workflow needed two macOS runner retries. Branch test/linux-cli-recovery adds [CLI recovery across keyring sessions](LINUX.md#encrypted-cli-recovery). It checks private history, new record IDs and lack of inherited access through real owner and SDK processes. No runtime or permission changes.

Two agents implemented the rejection cases and owner metadata checks. Focused tests first failed on missing helpers. Clean checkout 12b5f19 passed repository checks, ten Python tests, script and workflow lint, module verification, formatting, vet, Go tests, race detection, offline relocation, govulncheck and Gitleaks on macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0. The usual duplicate library and local signing warnings appeared. Independent review identified that umask 077 can hide broad file creation modes. Added a separate TestFileCommands run under 022 and confirmed it locally with the race detector. Review found no remaining blocker.

Keep [readiness gates](READINESS.md) open. Next verify restore from independent storage in a disposable GNOME desktop account after human review. At 12b5f19 the synthetic backup and identity directories shared one temporary filesystem. No personal clipboard, Keychain or desktop access. No deployment.

## M2-09 • Linux terminal and stdio handoff

PR #16 merged at be3718a and PR #15 merged separately at 63ba6ef. [Combined main CI](https://github.com/ronli-io/memosatchel/actions/runs/53189567262) passed. No independent human approval was visible in the PR #15 review list. Keep the [key custody review and desktop gates](READINESS.md) open.

The [isolated Linux test at 4b3ec46](https://github.com/ronli-io/memosatchel/actions/runs/53191372515/job/164717306631) passed all three stages of the [CLI rehearsal](LINUX.md#owner-and-stdio-rehearsal) with util-linux 2.41.5. The built executable refused piped commands, honored the locked collection and recovered approved access after daemon restart. The same reader session received denial immediately after revocation. See the final PR checks for the additional restricted adapter environment and stderr detection. The CLI fixture and keyring live only in temporary container storage.

Separate agents implemented the bounded terminal reader and SDK checks in cmd/memosatchel/native_*_test.go. Missing guard, prompt, response and diagnostic helpers failed compilation before implementation. Local focused race tests, vet, normal Go suites, repository checks, ten Python tests and shell and workflow lint passed on macOS 27.3 arm64 with Go 1.26.12 and SQLCipher 4.22.0. Duplicate linker warnings persisted. Independent review prompted stderr detection and found no remaining blockers. No personal clipboard or Keychain opt-in, production change or deployment.

Next verify a real disposable GNOME desktop login and logout on an approved test account. Do not infer provider support, human approval or desktop keyring protection from container checks. Reference SSD and live pilot evidence remain open.

## M2-01 and M2-09 • Linux owner keys

PR #14 merged at 442609f and main checks passed. Branch `feat/linux-secret-service` adds an opt-in [GNOME login keyring build](LINUX.md). The default Linux build still denies persistent keys. Clipboard export stays macOS-only. No new MCP operations or database migration. [ADR 0015](adr/0015-linux-keyring.md) requires independent human review under [governance](../GOVERNANCE.md).

The [isolated Linux run at e60deeb](https://github.com/ronli-io/memosatchel/actions/runs/53186449353/job/164701699965) passed with libsecret 0.21.7, GNOME Keyring 48.0-1 and dbus-daemon 1.16.6-0+deb13u1. It exercised binary keys, one winner among eight concurrent creators, private runtime directory checks, missing and locked service denial, backup restore and reopening SQLCipher after a new bus and daemon. The final patch also restricts the unavailable-service test to the isolated harness. Use PR checks for final revision evidence.

Separate agents implemented native lifecycle and MCP denial tests. Missing opt-in and runtime lock helpers initially failed compilation. The MCP tests detected an intentionally exposed key operation in a temporary test overlay. Independent agent review found no blocking issue and prompted stronger concurrency and explicit pass checks. Local verification uses macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0. Duplicate library and ad hoc signing warnings may appear. Linux verification uses hosted Docker because the local Docker volume lacked space. No personal Keychain or clipboard opt-in.

Next obtain human review and rehearse setup, lock, restart and cleanup on a disposable password-protected GNOME desktop. The container cannot establish desktop keyring protection at rest. Keep the [other readiness gates](READINESS.md) open, including reference SSD measurements. No deployment.

## M4-06 Linux comparison

### 2027-01-02 • M1-07 and M4-06 single-run checks

PR #14 merged at 442609f. PR #15 subsequently merged separately. Independent human review for Linux key custody remains unverified. Branch test/reference-evidence adds [single-run validation and a measured macOS sample](BENCHMARK.md#single-run-validation) at 9b212ed. Linux CI applies the same check to ordinary runs. No application, authorization, storage or deployment changes.

Agents tested the benchmark against malformed receipts and invalid reports. The missing assess function and five malformed ID cases initially failed. The new validator checks the pinned Go 1.26.12 fixture format. All 21,000 calls passed on the M3 Pro with SQLCipher 4.22.0. The linker warned about duplicate SQLCipher flags. Clean checkout add99e5 passed repository checks, ten Python tests, shell and workflow lint, module checks, formatting, vet, normal and race tests, offline relocation, govulncheck and Gitleaks. Independent review found no blocker and prompted documentation of Python 3.10+ on the host. Personal Keychain and clipboard tests stayed disabled. Next repeat on documented four-core, 8 GB SSD hardware and record deviations. See the [readiness gates](READINESS.md).

### Paired runs

PR #13 merged on main at d885113. Post-merge CI passed. That state alone does not document independent human approval. See [remaining gates](READINESS.md).

On perf/linux-paired, the [two hosted experiments](BENCHMARK.md#paired-linux-recall) at 66dc385 ran the pre-#13 and current search code in the same isolated container per job. Each job ran four trials. All 160,000 measured calls and 8,000 warmups passed. Eight-worker recall improved by 19.41% and 21.65% by mean of trial medians. Host differences remain unexplained. No application, dependency, authorization or deployment changes.

Agents implemented synthetic comparison tests and Linux context collection. Tests first failed on missing helpers. The first ancestor check assumed 40-character IDs and rejected this repository’s 64-character IDs. It now uses the checked-out revision length. A comparison test initially changed a warmup instead of a measured row. Independent review found no blocker and prompted snapshot labels. Both paired hosted jobs passed. Replaying the stored reports reproduced every summary row.

Use [the comparison procedure](OFFLINE.md#compare-two-search-implementations) on trusted revisions only. Normal checks have reverted to one CLI run. Next repeat the workload on a documented four-core, 8 GB SSD machine. The Docker fixtures use tmpfs. Do not infer physical drive latency, cross-host consistency or the cause of a prior regression from these samples. Keychain opt-in and live tests remain outside this work.

## Prior M4-06 common-term recall

PR #12 merged at 8faf2d5 and main CI passed. Branch perf/common-recall changes when the vault checks search postings against current grants. **Independent human review required before merge** under [governance](../GOVERNANCE.md). See [ADR 0014](adr/0014-ranked-posting-checks.md), implementation 3b81f23 and [paired results](BENCHMARK.md#ranked-posting-checks). No migration, new dependencies or client changes.

The vault checks every row of a ranked keyword page including the sixth. A mismatch discards the page and repeats the strict query once under the original transaction and cutoff. The final expiry check and audit remain in place. Two baseline and two revised runs passed 80,000 measured SDK calls. Common eight-worker p50 fell from 10.918–10.960 to 8.170–8.184 ms. The deliberately stale vault benchmark slowed from about 2.91 to 4.59 ms/op.

Agents added the full-rank SQLCipher oracle and repeated MCP order checks. The first oracle build lacked its helper and the initial SDK fake returned the wrong page. Discarded exploratory builds during that work. A temporary projection without rejection failed stale ranking and all four lookahead mutations. The integrated code passed three focused race runs on macOS 27.3 arm64 with Go 1.26.12 and SQLCipher 4.22.0. Independent review found no functional blocker and confirmed the governance gate.

Next obtain review of the posting comparison, fallback and audit boundary. Repeat on reference hardware, including the stale cost. Keychain opt-in, live pilot and deployment remain outside this run. See [readiness](READINESS.md).

## Prior M4-06 recall profiling

PR #11 merged at 82d6472 and its main CI passed. On perf/recall-evidence, 8a64eda and 36956f6 tighten the synthetic benchmark and add a [query breakdown](BENCHMARK.md#recall-by-query-class). No serving, authorization, storage or protocol changes. The final M3 Pro run passed 20,000 measured calls and 1,000 warmups with 8.848 ms aggregate eight-worker recall p50. The same run measured 10.959 ms for its common subset.

Agents independently built the mixed vault profile and fake response tests. Twelve negative cases initially exposed weak response validation. The new report and profile tests initially lacked helpers. Discarded a test run with an incomplete benchmark build and two CLI trials using incorrect assumptions about SDK numbers and metadata. Independent review identified unexpected top-level metadata. The real adapter requires permitting the pinned server identity. Final review passed after testing that exception. Keep the actual CLI in Linux CI.

Next compare common-term query plans using the [mixed profile](../internal/measure/README.md#mixed-vault-profile) and a reference SSD host. Check full reader isolation and ranking before adopting a change. The lock showed contention and a larger cache experiment did not show consistent improvement. Existing [readiness gates](READINESS.md) remain open. Keychain access and live operations were not requested.

## Linux isolation and macOS clipboard

PRs #7 through #10 merged on main through 07f9b2b. Earlier merge holds below are historical. The merge history alone does not establish human review. Follow [the remaining checks](READINESS.md) before any release.

On test/linux-isolation, 7dcf8dc adds [test-only Linux verification](OFFLINE.md#isolated-linux-checks) for M2-10 and an offline M3-06 prerequisite. Independent agents wrote the filesystem guard and handoff route checks. The lead integrated a read-only non-root container and hosted macOS clipboard test. Review found no blocker and led to explicit PASS requirements for focused checks. No production path, authorization or key store changed.

The local Docker build stopped at apt because the Docker volume was full. Removed the newly pulled test image only. No global cleanup. [Hosted Linux verification](https://github.com/ronli-io/memosatchel/actions/runs/53135613292/job/164541644559) passed three disconnected handoffs and three trials each at zero and 128 KiB free on an isolated 16 MiB tmpfs. All ten packages passed normal and race tests with SQLCipher 4.22.0 on Linux amd64, Go 1.26.12. [Eight-worker median recall](BENCHMARK.md#linux-with-external-routes-disabled) was 12.222 ms against a 10 ms goal. Next profile the mixed workload and verify on reference hardware.

The [hosted macOS job](https://github.com/ronli-io/memosatchel/actions/runs/53135873241/job/164542462212) at 2cdaa6f passed the real clipboard comparison and preserved the marker after withdrawal. No personal clipboard access.

macOS 27.3 arm64, Go 1.26.12 and SQLCipher 4.22.0 passed module verification, tidy diff, formatting, vet, normal and race tests, build, offline relocation, repository checks, govulncheck 1.11.0 and Gitleaks. Existing duplicate linker and local signing warnings persist. Isolated Keychain tests skipped. Linux persistent keys, physical storage faults, power loss, external assistant support, live hosting, participant study and managed service remain open.

## Prior process interruption and restart

**test/migration-interruption** builds on [PR #9](https://github.com/ronli-io/memosatchel/pull/9) at 7ca36bc. See 83f1353 for [upgrade recovery measurements](BENCHMARK.md#interrupted-upgrade) and b555de1 for [listener ownership](adr/0013-owner-restart.md). This completes the local interruption follow-up to M4-06. Use the [owner recovery steps](RECOVERY.md#interrupted-owner-or-upgrade).

Synthetic subprocesses exit immediately before and after commit. Direct encrypted inspection distinguishes rollback to schema 7 from preserved schema 8. Both cases pass two subsequent unlocks with reader checks. A persistent MCP client observes unavailable, locked, restored access and withdrawal. Initial restart failed with address already in use. The old listener also allowed a second owner after socket deletion.

Separate agents implemented journal checks and persistent client coverage. Independent review prompted a platform guard, clearer stale socket guidance and bounded benchmark calibration with cleanup per iteration. Default calibration passed at 12 and 13 iterations. Recheck found no blocker.

macOS 27.3 arm64, Go 1.26.12, SQLCipher 4.22.0. Three focused race trials, gofmt, module verification and tidy diff, vet, normal and race suites across ten packages, encrypted subprocess tests, build, offline relocation, repository checks, govulncheck 1.11.0 and Gitleaks passed. Native linker and local signing warnings persist. Isolated Keychain opt-in, Linux runtime, physical disk faults and power loss untested.

Repeat benchmarks on the reference host when available. M3-06 requires live operational evidence and security review, M4-07 requires approved consent and participants, and M5 requires managed confidentiality, availability and cost evidence. No deployment or enrollment.

## Prior capacity work

**Storage-full recovery on test/upgrade-disk-full** from 15bf50b. Implementation ac8dfca depends on [PR #8](https://github.com/ronli-io/memosatchel/pull/8) and [PR #7](https://github.com/ronli-io/memosatchel/pull/7). Independent human review of grant enforcement is outstanding. M4-07 enrollment and M3-06 remain closed.

## SQLite capacity failure and retry

Read the [owner instructions](RECOVERY.md#storage-full-during-unlock) and [reproduction steps](BENCHMARK.md#capacity-failure-and-retry). TestUpgradeDiskFull exercised two connection-local page limits against 4,096 synthetic records. Both produced SQLITE_FULL and closed the handle. Before retry, all four legacy indexes, grants, revisions and share records survived direct encrypted inspection. Normal unlock and a second restart passed. Physical disk exhaustion and interrupted journal writes remain untested.

Agents implemented legacy verification and fake MCP redaction and dispatch tests. The lead integrated the page-limit cases and owner message. Initial tests failed on missing finishOpen, ErrUnlockFull and commandFailure. Independent review found no blocker and recommended typed error classification tests. TestIsFull checks wrapped errors, lookalike text and unrelated I/O errors. No database limit is set by production code.

macOS 27.3 arm64, Go 1.26.12, SQLCipher 4.22.0. Three focused race runs, gofmt, module verification and tidy diff, vet, normal and race suites across ten packages, encrypted subprocess integration, build, offline relocation, repository and diff checks, govulncheck 1.11.0 and Gitleaks passed. Isolated Keychain opt-in skipped. Native linker and signing warnings persist.

The process interruption follow-up is recorded above.

## Prior upgrade measurements

**Schema 8 measurement follow-up** on perf/schema-upgrade-rehearsal from 7178615. The test code is eb183b1. [PR #7](https://github.com/ronli-io/memosatchel/pull/7) still needs independent human review of grant enforcement. No new runtime behavior, live study or deployment.

## First unlock and temporary disk use

Read the [nine recorded trials](BENCHMARK.md#schema-8-upgrade-rehearsal) and [rollback guidance](RECOVERY.md). On this M3 Pro the median first unlock took 30.63 ms for 10,000 short grants, 336.02 ms for 100,000 short grants and 354.93 ms for 10,000 longer grants. The largest sampled extra logical size was 41.33 MiB. This excludes backup copies and does not define a minimum free-space requirement.

Two agents implemented the sampler and integrity checks. The lead added reconstructed encrypted fixtures, timing and integration. Initial tests lacked seedUpgrade and checkLegacyIndexes. Independent review prompted a preflight check of all four source indexes and a negative test for an empty index. Recheck found no blocker. The sampler test uses virtual time for transient journal growth. TestSchemaUpgradeRehearsal verifies the real migration and restart in CI. TestPostingUpgrade separately covers rollback.

Go 1.26.12, SQLCipher 4.22.0, macOS 27.3 arm64. Formatting, module verification and tidy diff, vet, normal and race tests across ten packages, encrypted subprocess integration, relocated package, govulncheck 1.11.0, Gitleaks, repository and diff checks passed. Isolated Keychain testing skipped. Native linker and local signing warnings persist.

Next confirm human review and merge status for the grant changes. A useful offline follow-up is a controlled SQLite full-disk failure and retry using a disposable synthetic vault. Keep [M4-07](PILOT.md) and M3-06 gated.

## Prior latency follow-up

**M4-06 latency follow-up on perf/authorized-recall** from 30c3ab6. Implementation 5b9e499. [PR #6](https://github.com/ronli-io/memosatchel/pull/6) merged the offline rehearsal. M4-07 participation and M3-06 remain gated. No deployment.

## Schema 8 • Direct grant lookup

Read [ADR 0012](adr/0012-grant-postings.md), [recovery](RECOVERY.md) and [full measurements](BENCHMARK.md). The eight-worker median was 10.781 ms before and 9.182, 8.899 and 9.442 ms afterward. The 100-question test held at 95 hybrid hits with no forbidden results. The host exceeds the four-core, 8 GB reference. No general latency guarantee.

Two agents covered common-term ordering and repeated MCP calls. The lead integrated migration, writes, query, fixture and measurements. The benchmark initially lacked its seed helper. The first row-ID experiment collided when the highest grant was deleted. TestPostingUpgrade and TestPostingIdentity failed before schema 8. The explicit auto-incrementing key prevents committed ID reuse. Tests cover rollback, retry, stale rows, changed wording and recipient isolation. Independent read-only review found no blocker and recommended disk-space guidance and TestPostingWrongReader. Both are included.

Go 1.26.12, SQLCipher 4.22.0, macOS 27.3 arm64. Repository and diff checks, module verification, tidy diff, formatting, vet, uncached normal and race tests for ten packages, encrypted subprocess integration, build, relocated package, govulncheck 1.11.0 and Gitleaks passed. Isolated Keychain opt-in skipped. Duplicate library and local signing warnings persist.

Next verify the grant lookup and migration with independent human review. Reproduce on reference hardware when available. A useful offline follow-up is measuring upgrade time and peak disk requirements on large synthetic schema 7 vaults. Keep the [pilot gates](PILOT.md) closed pending approval and consent.

## Prior M4-07 preparation

**M4-07 offline preparation only** on feat/pilot-rehearsal from 24c5459, rehearsal commit 89ad3d8. The live study remains open as an acceptance case. Enrollment is closed. No participants, provider trials, deployment or study results. GitHub reports [PR #3](https://github.com/ronli-io/memosatchel/pull/3), [PR #4](https://github.com/ronli-io/memosatchel/pull/4) and [PR #5](https://github.com/ronli-io/memosatchel/pull/5) merged into main through db9fea8. No independent review was visible in their GitHub review lists. Verify human review separately before any live study. Earlier status entries are historical.

## M4-07 • Offline rehearsal

Start with the [draft protocol](PILOT.md) and [synthetic checks](pilot/REHEARSAL.md). The 600-second attempt cap, withdrawal through day 21 and deletion by day 22 are proposals for human review. Two agents prepared the participant sheet and task cards. The lead integrated the protocol, scoring checks and SQLCipher rehearsal. The repository check initially failed on the missing rehearsal. The final version passed and rejected four temporary mutations covering unbalanced assignment, a missed timing target, a disclosure override and an impossible cohort count.

Independent review flagged a missing safety hold disclosure, public answers accessible through search and an isolation probe after revocation. Fixed all three and obtained an independent recheck. TestPilotCards verifies both approved handoffs, both forbidden project and budget probes with both readers live, exact brief copying in memory and denial after revocation.

macOS 27.3 arm64, Python 3.15.3, Go 1.26.12 and SQLCipher 4.22.0. Repository check, module verification, tidy diff, gofmt, vet, uncached normal and race tests across ten packages, encrypted subprocess integration, build, offline relocation, govulncheck 1.11.0, Gitleaks and diff checks passed. Isolated Keychain opt-in skipped. Native linker and signing warnings persist. No runtime changes or new latency claims.

Next is independent human review of the build and protocol. Verify the proposed provider pair, secure contact, dates, withdrawal process and approval record privately before inviting anyone. Consent must precede assignment. Keep M3-06 gated. While waiting, investigate the [eight-worker median](BENCHMARK.md) with synthetic data. Do not put completed study forms in the checkout.

## Prior M4-06 status

**M4-06 evaluated on feat/hybrid-recall** from 486600e. Code 4cfb452 builds on [PR #4](https://github.com/ronli-io/memosatchel/pull/4) and [PR #3](https://github.com/ronli-io/memosatchel/pull/3). Independent human authorization review remains open. No deployment or pilot.

## M4-06 • Local retrieval

Read [ADR 0011](adr/0011-local-recall.md) and [raw measurements](BENCHMARK.md). TestRetrieval100 scored 93 literal and 95 hybrid top-five hits on 100 synthetic questions with zero forbidden results. The vocabulary was informed by this fixture. Three packaged trials passed all 60,000 measured response checks. Eight-worker recall p50 was 10.059417, 9.845667 and 9.9985 ms against a 10 ms target. Tail latency met the local budget. Consistent median compliance remains unproven.

Two agents implemented domain vocabulary and fake MCP contract coverage. The lead integrated authorized FTS fallback and the benchmark. TestHybridScope, TestHybridPriority, TestSchedule and TestValidateResponses failed before implementation. Tests now cover hypothetical claims, separate personal balances, revoked briefs, stale grants, resume order and exact benchmark wording. Independent static review found no blocker. Added coverage for eight versus nine terms, matching private records and same-space recipient isolation.

Go 1.26.12 and SQLCipher 4.22.0 on macOS arm64. Module verification, tidy diff, gofmt, vet, uncached normal and race tests across ten packages, real encrypted subprocess integration, build, relocated package, govulncheck 1.11.0, Gitleaks and repository checks passed. Keychain opt-in skipped. Native library and local signing warnings persist.

Next is M4-07 preparation. Draft a two-week, 12-person crossover protocol with synthetic equivalent tasks, voluntary aggregate counts, provider limitations and withdrawal instructions. Human review and participant consent must precede the study. Keep M3-06 gated. Profile common-term latency on reference hardware when available.

## Prior M4-05 status

**M4-05 implemented on feat/conflict-review** from 1ede5fe. Implementation ff45032. M4 depends on [PR #3](https://github.com/ronli-io/memosatchel/pull/3). Independent human authorization review remains open. No deployment.

## M4-05 • Conflict review and undo

Read [ADR 0010](adr/0010-conflict-review.md), [owner commands](OWNER.md#review-conflicts-and-undo) and [recovery](RECOVERY.md). Two agents implemented undo and fake MCP denials. The lead integrated schema 7, decision checks, evidence handling and terminal commands. Initial tests failed on missing methods and commands. TestCompetingEdits, TestNoteDecision, TestStaleNoteDecision and TestConflictConsole cover paused senders, competing edits, stale previews, deletion and confirmation cancellation.

Independent review found lost evidence warnings after relinking. TestUndoUnsupported reproduced the loss. All five variants passed after scoping warnings by revision and handling link changes. Independent static recheck found no further blocker.

Go 1.26.12 and SQLCipher 4.22.0 on macOS arm64. Module verification, tidy diff, formatting, vet, uncached normal and race suites across ten packages, encrypted subprocess integration, build, relocated package, govulncheck 1.11.0, Gitleaks and repository checks passed. See [benchmarks](BENCHMARK.md). Keychain opt-in skipped. Duplicate library and local signing warnings persist.

Next is M4-06. Establish lexical recall on labeled synthetic fixtures with expired, revoked and cross-recipient distractors before evaluating hybrid retrieval. Keep M3-06 and the pilot gated.

## Prior M4-04 status

**M4-04 implemented locally on feat/private-archives** from f85528a. M4 remains local and depends on PR #3. Independent human review remains required for authorization changes.

## M4-04 • Private archives

See [archive commands](ARCHIVES.md), [ADR 0009](adr/0009-private-archives.md) and [recovery limits](RECOVERY.md). Schema 6 adds one-shot owner access and explicit evidence links. No model tool can read a transcript. Expiry denies reads immediately and cleanup commits on unlock or a successful pruning transaction. Backups exclude archives, links and unsupported flags.

Two agents implemented domain policy and fake MCP denial tests. The lead integrated schema, retention, terminal confirmation and removal. Initial red cases lacked archive APIs and commands. Independent review reproduced stale grant counts after expiry. TestArchiveExpiryPreview failed at the exact deadline, then passed after applying pruning to PreviewRemote. Recheck passed. TestArchiveIsolation, TestArchiveRemoval, TestArchiveRestart, TestArchiveRollback and TestArchiveCommands cover isolation, single-use permissions, rollback, correction protection and shared evidence.

Go 1.26.12 and SQLCipher 4.22.0 on macOS arm64. Formatting, module verification and tidy diff, vet, normal and race suites across ten packages, encrypted subprocess tests, relocated package, repository checks, govulncheck 1.11.0, Gitleaks and diff checks passed. Keychain opt-in skipped. Native linker and signing warnings persist. See [measurements](BENCHMARK.md). Next case is M4-05 conflict review and undo.

## Prior M4-03 status

**M4-03 implemented locally on feat/notes-rescan** from 3438730. [PR #3](https://github.com/ronli-io/memosatchel/pull/3) still needs independent human authorization review. Local M4 branches build on that pending work. No hosted checks for M4, provider access or deployment.

## M4-03 • Owner-confirmed incremental rescans

Read the [rescan guide](NOTES.md#rescan-the-same-source), [migration notes](RECOVERY.md) and [ADR 0008](adr/0008-note-checkpoints.md). Accepted revisions invalidate grants. Manual scans leave owner edits intact. Missing counts cover schema 5 additions and updates only. Restore excludes source mappings, checkpoints and suppression markers.

Separate agents implemented the revision policy and fake MCP denials. The lead integrated schema 5, checkpoint writes, suppression management and console commands. Initial tests failed on missing checkpoint methods and status commands. TestRescanAtomic forces a checkpoint failure after a revision change, verifies rollback including grants, then retries. TestRescanUpgrade and TestNotesRescan cover migration, restart, duplicates, cancellation and explicit reset. Independent review found no blocker. It prompted a regression test and coverage warning in preview and status for legacy records.

Go 1.26.12 and SQLCipher 4.22.0, macOS arm64. Module verification, tidy diff, gofmt, vet, normal and race suites for ten packages, real encrypted subprocess integration, relocated package, govulncheck 1.11.0, Gitleaks, repository and diff checks passed. Reuse the M2 commands below. Keychain opt-in skipped. Native linker and relocation warnings persist. See [500-row measurements](BENCHMARK.md).

Original M4-04 handoff. Start with a failing acceptance test that a notes import without separate archive opt-in stores no transcript or raw file. Define archive retention, independent retrieval permissions and deletion behavior before adding storage. Keep M3-06 gated.

## Prior M4-02 status

**M4-02 implemented locally on feat/historical-notes** based on M4-01 at 112258c. PR #3 still requires independent human review. Keep both pilot cases separate from the pending authorization PR. No live provider or deployment enabled.

## M4-02 • One-time structured notes

Use [the fixture guide](NOTES.md) and [ADR 0007](adr/0007-historical-notes.md). Schema 4 preserves schema 3 consent. Preview is owner-only. Confirmation reparses the same input in the same unlock and compares the plan before writing private rows atomically. Mapping and deletion suppression stay in the original vault. Portable recovery or changing source labels permits reimport. No archive or ongoing sync.

Separate agents implemented the bounded parser and fake MCP contracts. The lead integrated migration, owner commands, private import, suppression, rollback tests and [batch measurements](BENCHMARK.md). Red tests showed missing APIs and a fixture accidentally repeating a rejected ID. The fixture now changes a different row to test file substitution. Independent review found no blocker and prompted explicit recovery and source-label limits. The reviewer's first offline toolchain command failed with checksum checks disabled. Retrying with only the proxy disabled passed.

Go 1.26.12, SQLCipher 4.22.0 on macOS arm64. Repository checks, formatting, module verification, tidy diff, vet, normal and race suites across ten packages, real encrypted and subprocess integration, offline relocation, govulncheck 1.11.0, Gitleaks and diff checks passed. Reuse M2 commands below. Keychain opt-in skipped. Native linker and relocation warnings persist. No hosted M4 run. TestNotesPrivate, TestNotesUpgrade, TestIngest and TestIngestOwnerBoundary cover key paths.

Original M4-03 handoff. Start with a failing rescan test for a newer revision of an existing source ID. Preserve owner corrections, suppress deleted sources and advance checkpoints only after successful transactions. Keep live M3-06 gated.

## Prior M4-01 status

**M4-01 implemented locally on feat/capture-pause.** This branch builds on c194e9b from [PR #3](https://github.com/ronli-io/memosatchel/pull/3), which passed all four hosted checks and was awaiting mandatory human review at last check. Keep this branch separate from the pending PR. M3-06 remains open. No provider or live pilot was enabled.

## M4-01 • Local capture consent and pause

Read [ADR 0006](adr/0006-capture-pause.md), [upgrade precautions](RECOVERY.md) and the [owner commands](OWNER.md#capture-controls). Schema 3 migrates on successful unlock, clearing previous automatic opt-ins. Use synthetic data only. Connection-wide pause blocks new submissions, retries and approvals. Authorized recall continues. Resume returns to manual review. No per-session exclusion or provider queue control exists.

Separate agents implemented domain policy and MCP contracts against a fake. The lead integrated the migration, owner consent prompt, application policy, HTTP and subprocess tests. Red tests exposed missing consent, pause and migration support. TestCaptureMigration, TestCaptureConsent, TestCapturePause, TestPlannerCapturePause and TestPlannerLifecycle cover upgrade, persistence, isolation, reconnect and existing sessions. Independent review identified a 403 for combined-scope recall during pause. TestPausePreservesOAuthRecall reproduced it. The handler now drops proposal access from that token while preserving authorized recall and denying a proposal-only bearer.

Independent recheck passed. Go 1.26.12 and SQLCipher 4.22.0 on macOS arm64 passed module verification, tidy diff, gofmt, vet, normal and race tests across ten packages, real encrypted integration, offline relocation, govulncheck 1.11.0 and Gitleaks. Use the M2 verification commands below. Keychain opt-in skipped. Native duplicate linker and package signing warnings persist. [TLS measurements](BENCHMARK.md) are synthetic. No hosted run for M4-01 yet.

Original M4-02 handoff. Define a bounded synthetic export and write preview and cancellation tests before persisting anything. Keep imported text out of logs, require explicit owner action and preserve the separate recovery format. See [the acceptance matrix](PLAN.md). Human review remains required for authorization changes.

## Prior M3 status

**M3-01 through M3-05 and M3-06a verified offline. M3-06 is open.** Work started from the M2 merge c9af449. No remote listener, real identity provider, deployment or new publishing job. Next action is human security review of [ADR 0004](adr/0004-remote-boundary.md) and the [threat model](THREAT_MODEL.md) before enabling any hosted path. Check the [M3 matrix](PLAN.md) for operational gates.

## M3-06a • Offline consent checks

From 79f1908, the [owner preview](OWNER.md) uses the same scope calculation as the OAuth resource. TestRemotePreview and TestPreviewRemoteExpiry cover narrowing, withdrawal, expiry, privacy and lock. TestPreviewMatchesResource checks the signed request path, idempotent retry, revocation and denial of pending approval. The preview grants no access.

Separate agents implemented manual review enforcement and fake MCP owner-command contracts. The lead integrated the scope policy, SQLCipher snapshot, terminal and signed HTTP tests. Initial tests exposed stale clipboard state and automatic approval of scoped submissions when local capture was enabled before or after binding. TestScopedProposalRequiresReview now checks actual inbox state. TestStreamableDeniesOwnerCommands covers 48 denial paths.

Independent read-only review found no blocker. Clarified that preview needs no follow-up action and revocation permanently affects local clients too. See [ADR 0005](adr/0005-remote-consent.md) for the local capture decision and remaining consent work.

The initial verification session ended without a recoverable result. The replacement run used Go 1.26.12 and SQLCipher 4.22.0 on macOS arm64. Module verify and tidy diff, formatting, vet, normal and race tests across ten packages, two-process integration, relocated build, govulncheck 1.11.0 and Gitleaks passed. Keychain opt-in skipped. See the M2 commands below. Hosted checks for the M3-06a branch and pull request subsequently passed at c194e9b.

## M3 evidence

| Case | Local verification |
| --- | --- |
| M3-01 | internal/domain/remote.go, internal/remote and internal/app/binding.go enforce pinned claims, expiration, local scope and revocation. TestBoundary and TestWrongAudience cover transport and token rejection. |
| M3-02 | internal/mcp/http.go uses the SDK for stateless POST. Fake contracts cover discovery, bounded input, diagnostics and unauthorized calls. |
| M3-03 | TestOAuthFlow runs discovery, S256 exchange, SQLCipher recall, withdrawal and revocation using the Go SDK over TLS via net.Pipe. See [measurements](BENCHMARK.md). |
| M3-04, M3-05 | internal/ledger and CLI TestOfflineRehearsal cover 18 signed events, evidence verification, publication failure, rollback, stale inventory and tampering. The [fixture key](LEDGER.md) has no external trust anchor. |

Three agents implemented domain policy, HTTP transport and ledger respectively. Lead integrated OAuth, vault bindings, CLI, measurements and documentation. Red tests caught a proposal-only token borrowing local recall rights for edits, cache header override and timeline ordering. A separate reviewer found SDK deadline detachment and case-insensitive filename acceptance. TestProposalCannotBorrowRecall, TestExpiredBinding and TestExactFilenames guard the fixes. Independent recheck passed.

Same native toolchain as M2 below, with golang-jwt/jwt/v5 5.3.1 and x/oauth2 0.35.0. Repository checks, formatting, module verification and tidy diff, vet, all ten packages including subprocess and encrypted tests, race, build, relocated package smoke, govulncheck 1.11.0, Gitleaks and diff checks passed. Use the commands below and the M3 benchmark command. Module cache was populated. Keychain-only tests were skipped for M3 because they require isolated opt-in. Native duplicate linker and ad hoc signature warnings persist.

Hosted run 52948428603 on the prior PR passed baseline and failed the macOS step with Go missing. The local workflow now installs Go and logs its selected version. Hosted verification passed on the feature branch, PR #2 and main at 79f1908 (run 52950624440). Keep live provider compatibility, enforced network isolation, independent signing, public history, recovery timing and observation claims open.

## M2 historical evidence

**M2 local alpha verified for the synthetic macOS target.** Last case M2-10.

| Case | Local verification |
| --- | --- |
| M2-01, M2-08 | TestRecovery, TestNoImportedAuthority, TestFileCommands and TestKeychainRecovery verify age and plaintext round trips, new IDs, history, source, dates, denied old token, no connections, malformed and truncated input, unrelated key, no overwrite and private files. TestRestoreRequiresKey guards against plaintext fallback. |
| M2-02, M2-03 | TestConnectionSetup, TestRecordsAndRemoval, TestMigration, TestLocalCommands and the M1 lifecycle cases cover typed records, project keys, per-space scopes, exact shares and expiry. |
| M2-04 | TestStage, TestCaptureRulesAndBatch and TestPlannerLifecycle exercise preview, owner editing, rejection, atomic rollback, safe opt-in capture and edit grants. MCP tests check strict inputs and redacted responses. |
| M2-05 | TestRetrieval100 scored 93/100 top five with zero forbidden results. Scope and ranking tests cover pins, labels and stale postings. |
| M2-06, M2-07 | TestLockDuringRead, TestRestartAndConcurrentCorrection, TestIndexDeletionMode and TestRecordsAndRemoval cover lock serialization, stale writers, index deletion, content removal and 30-day pruning. Terminal activity pages and share inspection live in internal/app and internal/owner. |
| M2-09 | TestDemo and TestPlannerLifecycle use actual MCP client and server subprocesses. Creation, approval, edit, deletion, revocation and offline state passed. |
| M2-10 | The private macOS package relocated under an empty home and system-only PATH. The packaged benchmark had 20,000 measured calls and zero errors. See [measurements](BENCHMARK.md). |

Supported test client on 2026-12-31 was the official Go MCP SDK v1.9.1 over local stdio with file-bound bearer credentials. No plan, region, cloud service or vendor application participated. No separate physical Mac, enforced network isolation, Linux port, real clipboard write, hosted CI, vendor client or human security review was tested. Use synthetic data. Human governance review remains pending before publication.

## Continuation

- Follow [ADR 0003](adr/0003-local-alpha.md), [owner workflow](OWNER.md), [recovery](RECOVERY.md) and [offline packaging](OFFLINE.md). Persistent init has no connections. The M1 A/B/C seed remains for internal test fixtures. The first unlock migrates schema 1 to 2.
- Separate agents implemented local policy and console, search and evaluation, and MCP fake contracts, process smoke and packaging. The lead integrated schema, record lifecycle, review, recovery, security checks and evidence. A separate read-only reviewer signed off after rechecking the fixes. No production credentials or real memories were used.
- Red tests exposed missing features, ambiguous tool arguments, unsafe restore routing, imported runtime IDs, preference overreach, retained FTS postings and legacy history that could be exported but failed import. The fixes include separate recovery entry points, a shared snapshot validator, fresh IDs, a narrow preference list and secure deletion. The first module scan flagged three unused x/crypto paths. Pinning v0.59.0 cleared the scan. The first benchmark session lost its final output during a session change. Complete replacement runs are recorded.
- Follow-up risks include same-user access, partial credential screening, 64 MiB logical snapshots, old user-managed copies, ad hoc signatures without publisher authentication and remaining keyword misses. Native linking warns about duplicate SQLCipher flags. Private bundle relocation invalidates and replaces local ad hoc signatures as expected. The synthetic result is close to the latency budget.

## M2 verification commands

A clean local clone at 5047e72 with a fresh build cache and the existing module cache passed the following build, offline smoke, normal, race, Keychain, retrieval and security checks. The fully packaged workload ran separately as described in the benchmark document.

macOS 27.3 arm64, Apple clang 21.0.0, Python 3.15.3, Go 1.26.12, SQLCipher 4.22.0, OpenSSL 4.1.1, age 1.4.0, MCP SDK 1.9.1, go-sqlite3 1.14.55, Gitleaks 8.30.1. The normal suites skip the Keychain-only cases. Run the explicit opt-in on isolated synthetic accounts. Local Unix socket permission is required.

```sh
. scripts/env.sh
python3 scripts/check_repo.py
go mod download
go mod verify
go mod tidy -diff
gofmt -l cmd internal
go vet ./...
go test -count=1 ./...
MEMOSATCHEL_TEST_KEYCHAIN=1 go test -count=1 -v ./internal/owner
go test -race -count=1 ./...
go test -count=1 -v -run TestRetrieval100 ./internal/app
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
gitleaks dir --redact --no-banner .
go build -o bin/memosatchel ./cmd/memosatchel
bash scripts/offline_test.sh
git diff --check
```

## M0 and M1 historical evidence

| Case | Verification |
| --- | --- |
| M0 | Origin github.com/ronli-io/memosatchel, single Go module, [runtime ADR](adr/0002-runtime.md), [licenses](../THIRD_PARTY.md), macOS CI definition, native Keychain create/load/delete and duplicate rejection |
| M1-01 · R1 | internal/storage TestEncryptedFTS checks wrong key, restart, FTS5, database and live rollback journal for a marker. internal/owner TestLocalInstallation reopens Keychain-backed data locked. TestDemo requires silent client and bridge stderr. |
| M1-02 · R4 | cmd/memosatchel TestDemo launches two actual SDK client processes and two stdio servers. Discovery and proposal scope, retries, conflicts and pending isolation passed. TestLifecycle checks the original receipt after approval. |
| M1-03 · R2–R5 | TestDemo checks exact short wording and hidden pricing. internal/app TestOtherProjectAndAudit verifies a second project, no cross-space grant, empty results without truncation and content-free event metadata. |
| M1-04 · R6 | TestLifecycle exercises stale edits, orphaned wording under a current ID, reapproval, deterministic expiry and revocation. TestRestartAndConcurrentCorrection requires one winner. TestDemo checks lock and revoke on live sessions. |
| M1-05 · R7–R9 | TestLifecycle compares preview with fake clipboard bytes and denies stale copy and revoked preview. TestOwnerCommands checks command handling and preview clearing. |
| M1-06 | internal/history TestSnapshot and TestRejectBeforeRendering exercise synthetic outcomes, rollback references, stale and unknown states, schema rejection and offline output. |
| M1-07 | [Raw measurements](BENCHMARK.md) show zero errors. Eight-worker recall p50 was 10.936 ms, above the 10 ms target. Hardware exceeded reference specifications. |

## M1 verification archive

macOS 27.3 arm64, Apple clang 21.0.0, Python 3.15.3, Go bootstrap 1.24.5, selected toolchain 1.26.12, SQLCipher 4.22.0, OpenSSL 4.1.1, SDK v1.9.1, driver v1.14.55, Gitleaks 8.30.1. Build configuration in scripts/env.sh. Executed successfully from the root with local socket access.

```sh
. scripts/env.sh
python3 scripts/check_repo.py
go mod download
go mod verify
go mod tidy -diff
gofmt -l cmd internal
go vet ./...
go test -count=1 ./...
MEMOSATCHEL_TEST_KEYCHAIN=1 go test -count=1 ./...
go test -race -count=1 ./...
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
gitleaks dir --redact --no-banner .
go build -o bin/memosatchel ./cmd/memosatchel
go test -count=1 -v -run '^TestDemo$' ./cmd/memosatchel
MEMOSATCHEL_TEST_KEYCHAIN=1 go test -count=1 ./internal/owner
bin/memosatchel history > bin/history.html
bin/memosatchel bench
git diff --check
```

All eight packages passed. Keychain tests opt in separately from the race run. A clean local clone at 50a8044 with empty Go module and build caches passed dependency download, verification, build, TestDemo, opt-in owner tests, repository check, full normal suite and stale history output. System packages were already installed. The runtime demo requires no vendor network service. Hosted CI, Linux, air-gapped installation, OS clipboard delivery, external assistant compatibility, network enforcement, crash dumps and production deployment were not tested.

## M1 failure and review record

- Initial offline check lacked the workflow. Recovered the baseline dotfiles from the handoff and extended them. Original tracked handoff and Finder metadata were left intact. Use current files for decisions.
- Sandbox restrictions blocked Git writes, Go downloads/cache and Unix socket binding. Reran authorized work with appropriate access. Early red tests lacked implementations. A late SQLCipher key hook failed restart. Opening with the key fixed it. Enforcing 0700 rejected a permissive test directory. The fixture now sets its mode. Client cleanup originally raced test context cancellation. Shutdown now precedes cancellation.
- First scanner run overlapped a CLI edit and failed package loading. Rerun found only a Windows module advisory GO-2026-5024. Updated x/sys to v0.44.0 and rescanned cleanly. Native linker warns about duplicate -lsqlcipher flags. Real cipher and marker tests passed.
- Separate agents implemented domain/history, MCP/Keychain and benchmark/QA documentation. Lead integrated persistence, CLI, fixture, process tests and CI. Independent read-only review reproduced receipt disclosure, stale FTS wording and missing token ignores. Added regression checks, bound results to authoritative grant wording, returned immutable receipts and guarded tracked files. Reviewer rechecked and signed off on d9edb19 and public documentation. Human governance review remains required before publishing.
