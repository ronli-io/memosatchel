# ADR 0010 • Owner conflict decisions

2027-01-01 • Proposed for human review

Use the existing pending proposal queue and recheck live permissions when applying a targeted edit. Keep unresolved file rows in the owner-supplied file. Persisting a second inbox would retain rejected content and need separate deletion rules. Bind each file decision to the current unlock, file bytes, destination, row classifications and conflicting record revisions. Display at most 20 comparisons at once.

Treat a chosen file version as an owner correction. Advancing the import cursor could let a later rescan silently replace an owner choice. Keep a SHA-256 fingerprint of the parsed variant with its record so identical conflicts stay dismissed. This metadata may allow guesses about known inputs if disclosed. Markers can accumulate until deletion. No fuzzy matching or automatic winner selection.

Undo appends the previous text under owner provenance. Rolling back a database snapshot would also roll back grants and deletions. Preserve evidence warnings per revision and flag copies of previously linked text for fresh review. Never transfer archive links or grants.

Schema 7 adds cascading decision markers and migrates existing unsupported flags to a composite record and revision key. It cannot reconstruct warnings already lost. Use a protected pre-upgrade copy for rollback. Portable snapshots omit markers and warnings.
