package app

import (
	"fmt"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// The sixth posting decides truncation even when it won't be returned.
// A stale posting in that position must neither count nor hide a later hit.
func TestStaleLookahead(t *testing.T) {
	for _, change := range []string{"id='different'", "body='WAREHOUSE'", "labels=' '", "labels=NULL"} {
		t.Run(change, func(t *testing.T) {
			v, token := searchVault(t)
			for i := range 7 {
				seedSearch(t, v, fmt.Sprintf("id%d", i), "Inventory", "B", "warehouse", "", false)
			}
			if _, err := v.db.Exec("update ftsB set " + change + " where id='id5'"); err != nil {
				t.Fatal(err)
			}
			for _, truncated := range []bool{true, false} {
				if !truncated && v.Unshare("id6", "B") != nil {
					t.Fatal("withdraw last grant")
				}
				got, err := v.Recall(token, domain.Recall{Query: "warehouse"})
				if err != nil || len(got.Items) != 5 || got.Truncated != truncated {
					t.Fatal("incorrect lookahead")
				}
				for i, item := range got.Items {
					if item.ID != fmt.Sprintf("id%d", i) {
						t.Fatal("incorrect order")
					}
				}
			}
		})
	}
}

// Stale literal hits must not suppress expansion. The expanded query can
// encounter those same stale postings again. Only the final page is audited.
func TestStaleLiteralThenExpansion(t *testing.T) {
	v, token := searchVault(t)
	seedSearch(t, v, "live", "Inventory", "B", "Warehouse instructions.", "", false)
	for i := range 8 {
		seedSearch(t, v, fmt.Sprintf("old%d", i), "Inventory", "B", "Depot instructions.", "depot", false)
	}
	if _, err := v.db.Exec("update grants set body='Different wording.' where id like 'old%'"); err != nil {
		t.Fatal(err)
	}
	got, err := v.Recall(token, domain.Recall{Query: "Where is the depot?"})
	if err != nil || len(got.Items) != 1 || got.Items[0].ID != "live" || got.Truncated {
		t.Fatal("stale match blocked authorized expansion")
	}
	var count int
	var versions string
	if err := v.db.QueryRow("select count(*),min(versions) from events where operation='recall' and recipient='B'").Scan(&count, &versions); err != nil || count != 1 || versions != "live@1" {
		t.Fatal("expected a single audit of the visible revision")
	}
}
