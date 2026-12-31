package app

import (
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestExpiredBinding(t *testing.T) {
	v := localVault(t, true)
	if v.AddConnection("B", "Inventory", "both", 0) != nil {
		t.Fatal("fixture")
	}
	b, e := v.Bind("B")
	if e != nil {
		t.Fatal(e)
	}
	scoped := b.Scoped(true, true, time.Now().Add(-time.Second))
	if _, e := scoped.Recall(t.Context(), domain.Recall{Query: "atomic"}); e != domain.ErrDenied {
		t.Error("expired recall")
	}
	if receipt, e := scoped.Propose(t.Context(), domain.Proposal{Kind: "decision", Text: "atomic transfer", IdempotencyKey: "test"}); e != domain.ErrDenied || receipt.ProposalID != "" {
		t.Error("expired proposal")
	}
}
