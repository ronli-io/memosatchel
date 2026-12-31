# ADR 0003 • Local alpha portability and policy

Accepted 2026-12-31

Use filippo.io/age v1.4.0 (BSD-3-Clause, Go crypto dependencies) for authenticated file encryption with an independent generated X25519 identity. Write the identity and backup exclusively to owner-selected separate files mode 0600. No CLI secrets or plaintext temporary database. Losing the identity prevents recovery. Anyone with both files can decrypt. Review upstream notices before distribution.

A schema-versioned logical snapshot preserves spaces, current and historical private records, source, type, keys, dates and expiry. Exclude pending submissions, activity, grants, indexes, automation and all connection material. Full database copies risk restoring old authority. Plain JSON requires explicit owner acknowledgement. Import only into a fresh vault with a new Keychain key. Validate before committing. Old backups can reintroduce deleted content.

Migrate v1 on unlock in one transaction. Preserve current records, revisions and grants, mark missing source as legacy and type as fact, and rebuild recipient indexes. Drop already approved proposal copies because v1 lacks their record linkage. Previously pending submissions remain private. Later deletions remove linked proposals, revisions, sharing history and indexes. Rollback requires a separate pre-migration copy with original Keychain access.

Keep one FTS table per validated connection. Separate searchable labels from private fact keys. Permit only explicit opt-in capture of low-risk proposals as private records. No automatic disclosure. Keep macOS as the verified target and defer network services to M3.

The app now provisions no connections on init. M1 fixtures are restricted to tests and the benchmark. Transfer snapshots omit record IDs entirely. Allocate random IDs locally to prevent imported strings becoming disclosure metadata. Both export and import validate all historical revisions. The age and plaintext entry points are separate to prevent an empty identity path selecting a weaker format. The archive contains private history only. A raw key file is a bearer secret and must be stored separately.

Use the native CLI for batch review and activity. Restrict automatic capture to four literal formatting choices after opt-in rather than trust a model-supplied category. Screen obvious credential patterns locally. For search, prefilter space, expiry, revision and grant wording before limiting results, fetch revision timestamps as a projection and recheck eligibility when assembling replies. A covering index on record ID, space, current revision and expiry costs additional encrypted storage.
