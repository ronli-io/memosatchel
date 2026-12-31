# ADR 0007 • One-time historical notes

2026-12-31 • Local pilot

Use a bounded, versioned TSV fixture with one structured fact per row. A generic chat dump would require provider-specific parsing, retention choices and inference. Keep that work outside this adapter. The recovery importer creates an empty vault with fresh authority, so keep the historical import command separate.

The owner names the destination space and source. Preview and confirmation parse independently. Hold a file digest, metadata, per-row decision digest, unlock identity and path until the next command. Store no staging files. Compare the plan in the same transaction as private writes. Cancel on a mismatch. Preserve the source date and tag revisions as historical. No archive, automatic approval, indexing or sharing.

Schema 4 adds an encrypted source mapping. Hash the bounded space, source and item ID with unambiguous separators. The digest supports equality checks and does not hide predictable identifiers from anyone with database access. Retain only this reference and source revision when a record is deleted. Compare repeats to the first stored revision. Never overwrite owner corrections. Stable source updates and explicit suppression management belong to M4-03.

A schema 3 upgrade preserves pause and consent. Older versions apply prior migrations first. Portable snapshots omit the mapping. Earlier builds may reject snapshots containing the new historical source tag. Use a matching or newer build. Roll back only with the protected original vault copy.
