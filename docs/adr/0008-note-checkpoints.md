# ADR 0008 • Owner-confirmed notes rescans

2026-12-31 • Local pilot

Extend [Notes v1](0007-historical-notes.md) with explicit rescans. There is no authenticated upstream cursor or deletion feed. Use source revision numbers per item and a vault-local counter per space and source. A timestamp watermark could miss delayed items. Treat the source date as untrusted metadata. A missing row never requests deletion.

Accept a first observation at any supported revision. Later accept only the immediate successor of the last imported source revision when kind and local revision still match. Preserve prior revisions. Protect local corrections and skip gaps, conflicts, stale rows and suppressed IDs. Use normal correction to clear grants and search entries. An owner may clear one deleted ID marker with separate confirmation.

Schema 5 adds the last imported vault revision and a digest of the space and source to the mapping. Schema 4 rows start at local revision one because the previous adapter only inserted. Their original digest includes the item ID, so the source group cannot be reconstructed at upgrade. Count omissions only for records added or updated under schema 5. Retain old suppression markers. A portable restore loses this state.

Save the latest checkpoint in the same SQLCipher transaction as confirmed writes and grant withdrawal. Store the local generation, commit time and aggregate counts. A failed, cancelled or read-only scan leaves the prior checkpoint unchanged. Include the generation in the preview to invalidate stale confirmations. No scheduling, external sync, content logs or new dependency.
