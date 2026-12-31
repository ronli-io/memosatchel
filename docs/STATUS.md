# Development handoff • 2026-12-31

M0 and M1 complete for the macOS synthetic demonstration. Last case M1-07. Pre-alpha, no deployment or published release. Start M2 by writing a failing recovery test that restores a separate vault with **all prior connections disabled**. Choose a maintained backup format and independent recovery material in an ADR before implementation.

## Acceptance evidence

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

## Local verification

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

## Failure and review record

- Initial offline check lacked the workflow. Recovered the baseline dotfiles from the handoff and extended them. Original tracked handoff and Finder metadata were left intact. Use current files for decisions.
- Sandbox restrictions blocked Git writes, Go downloads/cache and Unix socket binding. Reran authorized work with appropriate access. Early red tests lacked implementations. A late SQLCipher key hook failed restart. Opening with the key fixed it. Enforcing 0700 rejected a permissive test directory. The fixture now sets its mode. Client cleanup originally raced test context cancellation. Shutdown now precedes cancellation.
- First scanner run overlapped a CLI edit and failed package loading. Rerun found only a Windows module advisory GO-2026-5024. Updated x/sys to v0.44.0 and rescanned cleanly. Native linker warns about duplicate -lsqlcipher flags. Real cipher and marker tests passed.
- Separate agents implemented domain/history, MCP/Keychain and benchmark/QA documentation. Lead integrated persistence, CLI, fixture, process tests and CI. Independent read-only review reproduced receipt disclosure, stale FTS wording and missing token ignores. Added regression checks, bound results to authoritative grant wording, returned immutable receipts and guarded tracked files. Reviewer rechecked and signed off on d9edb19 and public documentation. Human governance review remains required before publishing.
- Fixed demo scopes, synthetic schema, same-user trust and plaintext token files limit use. M2 still needs recovery, deletion and retention, richer review and grants, dynamic setup, aliases and tags, export/import, offline packaging and the labeled retrieval evaluation. See [threat model](THREAT_MODEL.md) and [plan](PLAN.md).
