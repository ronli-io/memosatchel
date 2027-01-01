package mcp

import (
	"context"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/domain"
)

type repeatVault struct{ fakeVault }

func (v *repeatVault) Recall(ctx context.Context, q domain.Recall) (domain.Result, error) {
	// The shared fake checks the exact query, mode and limit on every call.
	r, err := v.fakeVault.Recall(ctx, q)
	if err != nil {
		return domain.Result{}, err
	}
	switch v.calls.Load() {
	case 1:
		return r, nil
	case 2:
		r.Items[0].Text = "Confirm warehouse transfer"
		return r, nil
	case 3:
		return domain.Result{Items: []domain.Item{}}, nil
	default:
		return r, domain.ErrDenied
	}
}

// A warm SDK session must never reuse a previous result for identical input.
func TestRepeatedRecall(t *testing.T) {
	v := new(repeatVault)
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

	for i, tc := range []struct {
		name, want string
		failed     bool
	}{
		{"approved", `{"items":[{"id":"m_72","revision":3,"source":"owner","text":"Transfer atomically","updated_at":"2026-12-30T09:00:00Z"}],"truncated":false}`, false},
		{"reworded", `{"items":[{"id":"m_72","revision":3,"source":"owner","text":"Confirm warehouse transfer","updated_at":"2026-12-30T09:00:00Z"}],"truncated":false}`, false},
		{"withdrawn", `{"items":[],"truncated":false}`, false},
		{"denied", `{"error":"denied"}`, true},
	} {
		call(t, c, "memory_recall", recallJSON, tc.failed, tc.want)
		if v.calls.Load() != int32(i+1) {
			t.Fatalf("%s: expected one dispatch per request", tc.name)
		}
	}
}
