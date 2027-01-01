package mcp

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/domain"
)

type retrievalVault struct {
	fakeVault
	revoked atomic.Bool
}

func (v *retrievalVault) Recall(_ context.Context, q domain.Recall) (domain.Result, error) {
	v.calls.Add(1)
	if q != (domain.Recall{Query: "Who is the employer?", Mode: "search", Limit: 3}) {
		return domain.Result{}, domain.ErrInvalid
	}
	result := domain.Result{Items: []domain.Item{{
		ID: "job", Text: "Example Company", Revision: 1, Source: "owner", UpdatedAt: "2026-12-31T00:00:00Z",
	}}}
	if v.revoked.Load() {
		// Even a backend returning stale content alongside an error must fail closed.
		return result, fmt.Errorf("private-canary: %w", domain.ErrDenied)
	}
	return result, nil
}

// M4-06. Query expansion belongs behind the vault authorization boundary.
func TestRetrievalContract(t *testing.T) {
	v := new(retrievalVault)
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
	list, err := c.ListTools(t.Context(), nil)
	if err != nil || len(list.Tools) != 1 || list.Tools[0].Name != "memory_recall" {
		t.Fatal("unexpected retrieval tools")
	}

	const args = `{"query":"Who is the employer?","mode":"search","limit":3}`
	for _, tc := range []struct {
		name, input, want string
		revoked, failed   bool
		calls             int32
	}{
		{"question", args, `{"items":[{"id":"job","revision":1,"source":"owner","text":"Example Company","updated_at":"2026-12-31T00:00:00Z"}],"truncated":false}`, false, false, 1},
		{"revoked", args, `{"error":"denied"}`, true, true, 1},
		{"expansion", `{"query":"Who is the employer?","expand":true}`, `{"error":"invalid_input"}`, false, true, 0},
		{"mode", `{"query":"Who is the employer?","mode":"hybrid"}`, `{"error":"invalid_input"}`, false, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v.revoked.Store(tc.revoked)
			before := v.calls.Load()
			call(t, c, "memory_recall", tc.input, tc.failed, tc.want)
			if v.calls.Load()-before != tc.calls {
				t.Fatal("unexpected backend dispatch count")
			}
		})
	}
}
