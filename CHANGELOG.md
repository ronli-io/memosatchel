# Changelog

## Unreleased

### Cross-device memory

- Added [experimental device access](docs/DEVICES.md) for a trusted SSH host, including remote search, reviewed proposals and edits, a restricted pairing preview and MCP configuration. No daemon or key installation.

### Native macOS alpha

- Added a [local desktop build](docs/DESKTOP.md) with an encrypted practice session, private search and editing, proposal review, scoped sharing, recipient previews and lock controls. Persistent use awaits human security and isolated account testing.

### Getting started

- Added an offline [product page](index.html) with a hands-on sharing simulation and a macOS launcher for the encrypted two-client test.

### Owner recovery

- Added a warning for backup sync and close failures. Backup and plaintext export cleanup now checks the output file’s identity before removing it, preserving detected replacement files.

- The owner terminal now gives [backup retry guidance](docs/RECOVERY.md#storage-full-during-backup) when the filesystem reports a full volume or an exceeded quota. The Linux harness tests both archive and identity write failures.

### Linux verification

- Added a recovery rehearsal with separate temporary filesystems for the archive and identity. It restores into a fresh GNOME keyring and verifies that the vault reopens without access to either recovery input.

- Extended the Linux CLI rehearsal to verify encrypted recovery, four restore refusals and a fresh grant for a reader with the original name.

- Added an isolated end-to-end test of the owner executable and two stdio adapters. It checks terminal-only input, manual approval, locked-keyring denial, restart and live revocation.

### Extended pilot preparation

- Added an opt-in Linux owner build backed by libsecret and the GNOME login keyring. Linux without the tag still rejects persistent key access. Clipboard writes remain macOS-only. Added isolated keyring lifecycle and MCP boundary tests.

- Added an optional Linux comparison for two search implementations on the same runner. It checks the workload and error counts before reporting latency changes. Ordinary CI still runs one benchmark.

- Added single-run validation for macOS and Linux benchmark reports. It checks call counts, errors and latency targets at one and eight workers. Malformed synthetic proposal IDs now fail the benchmark.

- Reduced common-term recall work by validating the ranked page against current grants. A mismatch on any row, including the truncation lookahead, triggers a strict search in the same transaction.

- The synthetic benchmark now reports common, unique and missed queries alongside hybrid and aggregate recall. It rejects unexpected response metadata, inconsistent MCP text, duplicates and results outside the fixture reader’s grants.

- Added isolated Linux checks for a two-client handoff without external routes and a schema upgrade on a full 16 MiB temporary filesystem. Added a disposable hosted macOS clipboard check for reviewed wording and withdrawn access.

- On macOS and Linux, restarting after a crash can reclaim a stale owner socket. A second listener is blocked while the directory lock is held. Added encrypted upgrade interruption tests and a persistent MCP session restart test.

- The owner terminal now gives recovery guidance if SQLite reports a capacity limit during an existing vault’s unlock transaction. Added encrypted rollback and retry tests. MCP error responses remain generic.

- Added a synthetic schema 7 to 8 upgrade rehearsal with first-unlock timing, sampled journal and database sizes, and reader isolation checks after restart.

- Accelerated common-term search with a direct lookup for each grant. Schema 8 rebuilds reader indexes on upgrade. Back up the closed vault before first unlock.

- Added a draft two-week study protocol, participant choices, matched synthetic handoffs and offline checks for assignment, scoring, disclosure boundaries and revocation. Enrollment remains closed.

- Added local related-word matching for short English questions after literal misses. Keyword queries and the MCP schema are unchanged. The packaged benchmark measures this path separately.

- Added owner review for targeted edits and conflicting notes. Undo creates a private revision and clears grants. Schema 7 tracks file decisions and revision-specific evidence warnings.

- Added optional encrypted transcripts, one-time owner reads, mandatory expiry and revision-specific evidence links in schema 6. Removal can retain or delete dependent facts. Portable backups omit transcripts and evidence metadata.

- Added manual Notes v1 rescans, checkpoint status and confirmed deletion marker removal. Schema 5 keeps source and local revisions separate. Accepted updates clear previous sharing grants.

- Added owner-only preview, cancellation and private import of versioned historical notes. Schema 4 tracks source IDs for duplicate detection and deletion suppression inside the original vault.

- Added persistent per-connection pause and manual resume in the owner terminal. Pausing preserves recall and blocks pending approvals.
- Added immediate confirmation for local automatic preference capture. Schema 3 resets existing rules to manual review on upgrade. Back up before unlocking an older vault.

- Added the product baseline, contributor guidance, agent onboarding and offline repository checks. No application release yet.
- Added a macOS local demonstration with Keychain, SQLCipher FTS5, scoped MCP stdio tools, terminal review, correction, revocation and filtered briefs.
- Added two-process integration tests, offline synthetic deployment history, latency measurements and read-only CI checks.

### Local alpha

- New vaults start with no connections. Added project creation, scoped credentials, owner-only records, expiry, editable batch review and revision-specific grants. Existing M1 vaults upgrade on unlock.
- Added age backups, explicit plaintext export and private recovery with a new key, new record IDs and no permissions.
- Added authorized edit proposals, opt-in capture of four private formatting preferences, withdrawal, deletion, paged activity and 30-day metadata retention.
- Added approved search labels, pin-first resume, a 100-question evaluation and private relocatable macOS packaging. External provider support remains unverified.

### Owner-hosted beta preparation

- Added owner-only `remote-preview ID SCOPE` for offline access checks. New OAuth proposals require manual review even when local preference capture is enabled.

- Added an internal OAuth-protected MCP handler and offline SDK tests using in-memory TLS. The CLI opens no remote listener.
- Added `rehearse DIR` and `verify DIR` for signed synthetic deployment records, artifact checks and a local timeline.
