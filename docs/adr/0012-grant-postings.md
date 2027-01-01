# ADR 0012 • Direct grant lookup for local recall

2027-01-01 • Proposed for human review

The mixed workload repeatedly missed the eight-worker median budget. A direct vault benchmark isolated common keywords as the largest cost. Each matching full-text row used the recipient and record ID to locate a grant through a composite index. Each connection has its own search table.

Give each new grant an automatically allocated integer primary key. Use the same key as the FTS5 row ID. SQLite can seek to a grant directly. Preserve the unique recipient and record pair. Replacement allocates a fresh key even for identical wording. Use AUTOINCREMENT so a committed key cannot be reassigned after deletion. The extra sequence update happens on grants, outside the recall path.

Treat the key only as an internal lookup hint. Still require the authenticated recipient, current revision, space, both deadlines, record ID, grant body and labels to agree. Retain final expiry checks, auditing, exact label priority, stable ordering and the response cap. No query or answer cache, token change or MCP field. Never expose the sequence as a public ID.

Increasing SQLite's page cache produced little improvement in short trials. Driver statement caching slowed the common query in an exploratory run. A covering index would duplicate approved wording. An implicit row ID would lack a stable identity across database reorganization. Caching answers would complicate expiry and withdrawal.

Schema 8 rebuilds grants and every connection index from the grants in one encrypted unlock transaction. Discard old search postings, including stale copies. Rebuilding can require extra disk space, time and journal writes. Keep a protected copy of the closed vault and its original key access for rollback. Snapshot formats remain unchanged. See [recovery](../RECOVERY.md) and [measurements](../BENCHMARK.md).
