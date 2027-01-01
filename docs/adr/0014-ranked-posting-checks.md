# 0014 • Check posting agreement on the ranked page

2027-01-01 • Proposed for independent human review

[Profiling](../BENCHMARK.md#recall-by-query-class) showed that frequent keywords cost more than selective ones while the vault lock is held. A read can match thousands of approved records, although at most five and a lookahead are needed.

Keep the [schema 8](0012-grant-postings.md) posting key as a lookup hint. Continue filtering the authenticated recipient, space, current revision, grant expiry, record expiry and resume eligibility in SQL. The sort still uses exact grant labels, FTS5 rank, grant pin and record ID. Return wording from the authoritative grant. For keyword searches, project the comparison of posting ID, wording and labels with the grant as a boolean. SQL NULL is a mismatch. This allows SQLite to defer loading posting content for rows outside the ranked page.

Consider the ordered rows before checking agreement. Removing mismatches cannot change the first six if all six agree. If fewer than six exist, every row must agree. A mismatch anywhere in the page, including the sixth row, discards the entire attempt. Repeat once with agreement required before limiting. Use the same transaction, query, bindings and deadline cutoff. A database error fails the operation. An incomplete page never reaches the caller. Resume pins use strict selection directly. Final visibility checks, bounding and audit still run after candidate selection.

The strict retry costs an extra search when the index is stale. It avoids hiding later valid hits and prevents stale rows from inflating truncation. It does not repair the index. Different query planners may defer different amounts of work. Timing is not constant. No query cache, schema migration, dependency or protocol change. Roll back to the previous query on the same database.

Changing join order or calling BM25 explicitly gave little benefit. Reading FTS5 shadow tables directly would depend on internal column layouts. Dropping stale winners without refilling the page would change visible results. Relaxing the vault lock would require separate concurrency and revocation analysis.
