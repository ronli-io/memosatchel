package app

import (
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// M3-06a. The same connection can be used by local and scoped callers.
func TestScopedProposalRequiresReview(t *testing.T) {
	for _, tc := range []struct {
		name             string
		enableBeforeBind bool
	}{
		{"auto before binding", true},
		{"auto after binding", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := localVault(t, true)
			if err := v.AddConnection("Planner", "Inventory", "both", 0); err != nil {
				t.Fatal(err)
			}
			enable := func() {
				t.Helper()
				if err := v.Auto("Planner", true); err != nil {
					t.Fatal(err)
				}
			}
			if tc.enableBeforeBind {
				enable()
			}
			b, err := v.Bind("Planner")
			if err != nil {
				t.Fatal(err)
			}
			scoped := b.Scoped(true, true, time.Now().Add(time.Minute))
			if !tc.enableBeforeBind {
				enable()
			}
			p := domain.Proposal{Kind: "preference", Text: "Use metric units.", IdempotencyKey: "remote"}
			receipt, err := scoped.Propose(t.Context(), p)
			if err != nil {
				t.Fatal(err)
			}
			// A receipt always says pending. Check actual owner state.
			pending, err := v.Inbox()
			if err != nil || len(pending) != 1 || pending[0].ID != receipt.ProposalID {
				t.Fatal("scoped proposal bypassed owner review")
			}
			if err := v.Reject(receipt.ProposalID); err != nil {
				t.Fatal(err)
			}
			p.IdempotencyKey = "local"
			if _, err := v.Propose(b.token, p); err != nil {
				t.Fatal(err)
			}
			if pending, err := v.Inbox(); err != nil || len(pending) != 0 {
				t.Fatal("local opt-in lost")
			}
			var count int
			if err := v.db.QueryRow("select count(*) from records").Scan(&count); err != nil || count != 1 {
				t.Fatal("expected exactly one locally captured preference")
			}
		})
	}
}
