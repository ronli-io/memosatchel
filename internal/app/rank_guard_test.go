package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestCommonTermLiveRanking(t *testing.T) {
	v, token := searchVault(t)
	const body = "Warehouse rules."
	// Insert in reverse ID order. All keyword hits tie on relevance, so
	// the pinned one must precede the rest even though its ID sorts last.
	for i := 11; i >= 0; i-- {
		seedSearch(t, v, fmt.Sprintf("r%02d", i), "Inventory", "B", body, "", i == 11)
	}
	const exact = "Approved dispatch policy for the loading area."
	seedSearch(t, v, "z", "Inventory", "B", exact, "warehouse", false)

	// More than a full lookahead of high-ranking postings must be excluded
	// before applying the result limit. Leave the stale FTS entries intact.
	for i := range 12 {
		seedSearch(t, v, fmt.Sprintf("d%02d", i), "Inventory", "B", "Warehouse warehouse.", "warehouse", true)
	}
	for _, stmt := range []string{
		"update grants set expires=100 where id between 'd00' and 'd02'",
		"update records set expires=100 where id between 'd03' and 'd05'",
		"delete from grants where id between 'd06' and 'd08'",
		"update grants set body='Replaced.' where id='d09'",
		"update grants set labels='' where id='d10'",
		"update records set current=2 where id='d11'",
	} {
		if _, err := v.db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}

	check := func(truncated bool, want ...string) {
		t.Helper()
		got, err := v.Recall(token, domain.Recall{Query: "WAREHOUSE", Limit: 5})
		if err != nil || got.Truncated != truncated || len(got.Items) != len(want) {
			t.Fatal("wrong count or truncation")
		}
		for i, item := range got.Items {
			text := body
			if want[i] == "z" {
				text = exact
			}
			if item.ID != want[i] || item.Revision != 1 || item.Text != text {
				t.Fatalf("unexpected rank or wording at position %d", i)
			}
		}
	}
	for range 2 {
		check(true, "z", "r11", "r00", "r01", "r02")
	}
	if v.Unshare("z", "B") != nil || v.Correct("r11", 1, "Private replacement.") != nil {
		t.Fatal("withdraw winner and correct pin")
	}
	check(true, "r00", "r01", "r02", "r03", "r04")

	// Promote a previously unseen result, then expire it without a write.
	if v.Share("r10", 1, "B", body, 101, true) != nil {
		t.Fatal("pin")
	}
	check(true, "r10", "r00", "r01", "r02", "r03")
	v.clock = func() time.Time { return time.Unix(101, 0) }
	check(true, "r00", "r01", "r02", "r03", "r04")

	for i := 5; i < 10; i++ {
		if v.Unshare(fmt.Sprintf("r%02d", i), "B") != nil {
			t.Fatal("remove lookahead")
		}
	}
	check(false, "r00", "r01", "r02", "r03", "r04")
}
