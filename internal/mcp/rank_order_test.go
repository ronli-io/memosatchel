package mcp

import (
	"context"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/domain"
)

type rankedVault struct{ fakeVault }

func (v *rankedVault) Recall(ctx context.Context, q domain.Recall) (domain.Result, error) {
	r, err := v.fakeVault.Recall(ctx, q)
	if err != nil {
		return domain.Result{}, err
	}
	r.Items = append(r.Items, domain.Item{ID: "m_12", Text: "Check inventory", Revision: 1, Source: "owner", UpdatedAt: "2026-12-31T09:00:00Z"})
	r.Truncated = v.calls.Load() == 1
	if !r.Truncated {
		r.Items[0], r.Items[1] = r.Items[1], r.Items[0]
	}
	return r, nil
}

// Equal page lengths do not imply equal truncation. The adapter must preserve
// both decisions made by the vault on every request in the same session.
func TestRankedRecallOrder(t *testing.T) {
	v := new(rankedVault)
	a, b := sdk.NewInMemoryTransports()
	s, err := server(v, true, false).Connect(t.Context(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := sdk.NewClient(&sdk.Implementation{Name: "Reader", Version: "1"}, nil).Connect(t.Context(), b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	const high = `{"id":"m_72","revision":3,"source":"owner","text":"Transfer atomically","updated_at":"2026-12-30T09:00:00Z"}`
	const low = `{"id":"m_12","revision":1,"source":"owner","text":"Check inventory","updated_at":"2026-12-31T09:00:00Z"}`
	for _, want := range []string{
		`{"items":[` + high + `,` + low + `],"truncated":true}`,
		`{"items":[` + low + `,` + high + `],"truncated":false}`,
	} {
		call(t, c, "memory_recall", recallJSON, false, want)
	}
}
