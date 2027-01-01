package app

import (
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestCommonOrderParity(t *testing.T) {
	v, token := searchVault(t)
	for _, row := range []struct {
		id, text, labels string
		pin              bool
	}{
		{"intro", "Start here.", "", true},
		{"b", "Warehouse rules.", "", false},
		{"a", "Warehouse rules.", "", false},
		{"z", "Warehouse rules.", "", true},
		{"long", "Warehouse policy for loading dock transfers and packing.", "", false},
		{"repeat", "Warehouse warehouse warehouse.", "", false},
		{"label", "Confirm stock changes before dispatch.", "stock WAREHOUSE dock", false},
		{"partial", "Dispatch.", "warehouse-door", false},
	} {
		seedSearch(t, v, row.id, "Inventory", "B", row.text, row.labels, row.pin)
	}
	check := func() {
		t.Helper()
		for _, mode := range []string{"", "resume"} {
			want := baselineCommonOrder(t, v, mode == "resume")
			for _, limit := range []int{1, 5} {
				got, err := v.Recall(token, domain.Recall{Query: "WAREHOUSE", Mode: mode, Limit: limit})
				if err != nil || len(got.Items) != min(limit, len(want)) || got.Truncated != (len(want) > limit) {
					t.Fatalf("unexpected page for mode %q limit %d", mode, limit)
				}
				for i, item := range got.Items {
					if item.ID != want[i].ID || item.Text != want[i].Text || item.Revision != 1 {
						t.Fatalf("unexpected result for mode %q at rank %d", mode, i)
					}
				}
			}
		}
	}
	check()
	if v.Unshare("label", "B") != nil || v.Share("z", 1, "B", "No longer a match.", 0, false) != nil {
		t.Fatal("update grants")
	}
	check()
	if v.Unshare("repeat", "B") != nil {
		t.Fatal("withdraw repeated term")
	}
	check()
}

// The fixture contains only current grants for B. Read the full result set
// using FTS5's original hidden rank before applying any page boundary.
func baselineCommonOrder(t *testing.T, v *Vault, resume bool) []domain.Item {
	t.Helper()
	rows, err := v.db.Query(`select id,body from (
 select id,body,0 as phase,0 as priority,0 as score,pinned
 from grants where ?1 and recipient='B' and pinned=1
 union all
 select g.id,g.body,1,
 case when instr(' '||lower(g.labels)||' ',' warehouse ')>0 then 0 else 1 end,
 f.rank,g.pinned
 from ftsB f join grants g on g.posting=f.rowid
 where ftsB match '"WAREHOUSE"' and (not ?1 or g.pinned=0)
 ) order by phase,priority,score,pinned desc,id`, resume)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var items []domain.Item
	for rows.Next() {
		var item domain.Item
		if err := rows.Scan(&item.ID, &item.Text); err != nil {
			t.Fatal(err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return items
}
