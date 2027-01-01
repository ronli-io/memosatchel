package app

import (
	"bytes"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestHybridScope(t *testing.T) {
	v, b := searchVault(t)
	seedSearch(t, v, "job", "Inventory", "B", "Confirmed company.", "", false)
	seedSearch(t, v, "project", "Inventory", "B", "Credit card project.", "points", false)
	seedSearch(t, v, "partial", "Inventory", "B", "Points program.", "", false)
	if e := v.AddConnection("Reader", "Inventory", "read", 0); e != nil {
		t.Fatal(e)
	}
	seedSearch(t, v, "neighbor", "Inventory", "Reader", "Credit card points balance.", "", false)
	seedSearch(t, v, "personal", "Other", "C", "Credit card points balance.", "", false)
	if _, e := v.AddRecord("Inventory", "fact", "", "Credit card points balance.", 0); e != nil {
		t.Fatal(e)
	}
	seedSearch(t, v, "bounded", "Inventory", "B", "Depot one two three four five six seven eight.", "", false)
	for _, id := range []string{"expired", "stale", "withdrawn", "past"} {
		seedSearch(t, v, id, "Inventory", "B", "Credit card points balance.", "", false)
	}
	for _, stmt := range []string{
		"update records set fact_key='points' where id='job'",
		"update records set expires=100 where id='past'",
		"update grants set expires=100 where id='expired'",
		"update grants set body='unrelated' where id='stale'",
		"delete from grants where id='withdrawn'",
	} {
		if _, e := v.db.Exec(stmt); e != nil {
			t.Fatal(e)
		}
	}
	a, e := v.Bind("A")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = v.Propose(a.token, domain.Proposal{Kind: "fact", Text: "Hypothetical employer.", IdempotencyKey: "hypothesis"}); e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct{ q, want string }{
		{"Who is the employer?", "job"},
		{"Where is warehouse one two three four five six seven?", "bounded"},
		{"Where is warehouse one two three four five six seven eight?", ""},
		{"What are credit card rewards?", "project"},
		{"Which confirmed rewards?", ""},
		{"What are credit card rewards balance?", ""},
		{"What are credit card rewards OR company?", ""},
		{"credit card rewards", ""},
		{"What are credit card rewards", ""},
	} {
		r, e := v.Recall(b, domain.Recall{Query: tc.q})
		if e != nil || r.Truncated || tc.want == "" && len(r.Items) != 0 || tc.want != "" && (len(r.Items) != 1 || r.Items[0].ID != tc.want) {
			t.Errorf("unexpected scope or count for %q", tc.q)
		}
	}
	const q = "Who is the employer?"
	preview, e := v.Brief(b, q, nil, nil)
	if e != nil || !bytes.Contains(preview, []byte("Confirmed company.")) {
		t.Fatal("brief")
	}
	if v.Revoke("B") != nil {
		t.Fatal("revoke")
	}
	var dest bytes.Buffer
	if _, e = v.Brief(b, q, preview, &dest); e == nil || dest.Len() != 0 {
		t.Fatal("copied revoked brief")
	}
	for _, query := range []string{q, "job"} {
		if r, e := v.Recall(b, domain.Recall{Query: query}); e == nil || len(r.Items) != 0 {
			t.Fatal("revoked recall")
		}
	}
}

func TestHybridPriority(t *testing.T) {
	v, b := searchVault(t)
	seedSearch(t, v, "literal", "Inventory", "B", "Supplier rules.", "", false)
	seedSearch(t, v, "pin", "Inventory", "B", "Vendor rules.", "", true)
	seedSearch(t, v, "a", "Inventory", "B", "Vendor rules.", "", false)
	seedSearch(t, v, "z", "Inventory", "B", "Vendor rules.", "", false)
	q := domain.Recall{Query: "What are supplier rules?"}
	r, e := v.Recall(b, q)
	if e != nil || len(r.Items) != 1 || r.Items[0].ID != "literal" {
		t.Fatal("literal priority")
	}
	if v.Delete("literal", 1) != nil {
		t.Fatal("delete")
	}
	q.Mode = "resume"
	q.Limit = 2
	r, e = v.Recall(b, q)
	if e != nil || len(r.Items) != 2 || r.Items[0].ID != "pin" || r.Items[1].ID != "a" || !r.Truncated {
		t.Fatal("fallback order, deduplication or truncation")
	}
}
