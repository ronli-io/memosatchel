package app

import (
	"strconv"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// verifyUpgrade runs outside the timed unlock. Count all rows, including
// orphans that the serving join would otherwise silently exclude.
func verifyUpgrade(t testing.TB, v *Vault, count int, suffix string) {
	t.Helper()
	const readers = "BCDE"
	if count <= 0 || count%len(readers) != 0 {
		t.Fatal("invalid upgrade fixture size")
	}
	check := func(name, query string, want int, args ...any) {
		t.Helper()
		var got int
		if err := v.db.QueryRow(query, args...).Scan(&got); err != nil || got != want {
			t.Fatalf("upgrade verification failed for %s", name)
		}
	}
	check("schema", "pragma user_version", 8)
	for _, table := range []string{"records", "revisions", "grants", "shares"} {
		check(table, "select count(*) from "+table, count)
	}
	for offset, ch := range readers {
		reader := string(ch)
		table := "fts" + reader
		check("index size", "select count(*) from "+table, count/len(readers))
		// Require the exact synthetic project, recipient partition and approved
		// text for every posting. The unique recipient/id constraint plus the
		// canonical numeric range ensures that every expected ID occurs once.
		check("posting identity", `select count(*) from `+table+` f
 join grants g on g.posting=f.rowid and g.id=f.id and g.body=f.body and g.labels=f.labels
 join records r on r.id=g.id and r.current=g.rev
 join revisions h on h.id=g.id and h.rev=g.rev
 where g.recipient=? and g.rev=1 and g.expires=0 and r.expires=0 and r.space='Inventory'
 and g.labels='warehouse' and g.body='dispatch '||g.id||? and h.body='private '||g.id
 and g.id='item'||cast(substr(g.id,5) as integer)
 and cast(substr(g.id,5) as integer) between 0 and ?
 and cast(substr(g.id,5) as integer)%4=?`, count/len(readers), reader, suffix, count-1, offset)

		b, err := v.Bind(reader)
		if err != nil {
			t.Fatal("upgrade reader unavailable")
		}
		for _, n := range []int{offset, count - len(readers) + offset} {
			id := "item" + strconv.Itoa(n)
			r, err := v.Recall(b.token, domain.Recall{Query: id})
			if err != nil || r.Truncated || len(r.Items) != 1 {
				t.Fatal("missing or duplicate upgraded hit")
			}
			item := r.Items[0]
			if item.ID != id || item.Text != "dispatch "+id+suffix || item.Revision != 1 || item.Source != "owner" {
				t.Fatal("unexpected upgraded hit")
			}
		}
		for _, probe := range []string{"private", "item" + strconv.Itoa((offset+1)%len(readers))} {
			r, err := v.Recall(b.token, domain.Recall{Query: probe})
			if err != nil || r.Truncated || len(r.Items) != 0 {
				t.Fatal("failed upgraded isolation probe")
			}
		}
	}
}
