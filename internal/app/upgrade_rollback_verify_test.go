package app

import (
	"database/sql"
	"testing"
)

// Check the reopened database directly. A normal vault unlock would retry the
// migration and could conceal a damaged or missing schema 7 search index.
func verifyLegacyRollback(t testing.TB, db *sql.DB, count int) {
	t.Helper()
	const readers = "BCDE"
	if count <= 0 || count%len(readers) != 0 {
		t.Fatal("invalid rollback fixture size")
	}
	check := func(name, query string, want int, args ...any) {
		t.Helper()
		var got int
		if err := db.QueryRow(query, args...).Scan(&got); err != nil || got != want {
			t.Fatalf("rollback verification failed for %s", name)
		}
	}
	check("schema", "pragma user_version", 7)
	check("grants layout", "select count(*) from pragma_table_info('grants') where name='posting'", 0)
	check("migration debris", "select count(*) from sqlite_schema where name='old_grants'", 0)
	check("foreign keys", "select count(*) from pragma_foreign_key_check", 0)
	var integrity string
	if err := db.QueryRow("pragma integrity_check").Scan(&integrity); err != nil || integrity != "ok" {
		t.Fatal("rollback integrity check failed")
	}
	for _, table := range []string{"records", "revisions", "grants", "shares"} {
		check(table, "select count(*) from "+table, count)
	}
	check("share history", `select count(distinct s.id) from shares s
 join grants g on s.id=g.id and s.rev=g.rev and s.recipient=g.recipient
 where s.body=g.body and s.labels=g.labels and s.at=1798675200`, count)
	for offset, ch := range readers {
		fts := "fts" + string(ch)
		want := count / len(readers)
		check("index size", "select count(*) from "+fts, want)
		check("private postings", "select count(*) from "+fts+" where "+fts+" match 'private'", 0)
		// Count distinct expected IDs so a duplicate cannot hide a lost item.
		check("searchable grants", `select count(distinct g.id) from `+fts+` f
 join grants g on g.id=f.id and g.body=f.body and g.labels=f.labels
 join records r on r.id=g.id and r.current=g.rev
 join revisions h on h.id=g.id and h.rev=g.rev
 where `+fts+` match 'dispatch AND warehouse'
 and g.recipient=? and g.rev=1 and g.pinned=0 and g.expires=0 and r.expires=0 and r.space='Inventory'
 and g.labels='warehouse' and g.body='dispatch '||g.id and h.body='private '||g.id
 and h.source='owner' and h.updated='2026-12-31T00:00:00Z'
 and g.id='item'||cast(substr(g.id,5) as integer)
 and cast(substr(g.id,5) as integer) between 0 and ?
 and cast(substr(g.id,5) as integer)%4=?`, want, string(ch), count-1, offset)
	}
}
