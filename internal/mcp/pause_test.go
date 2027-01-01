package mcp

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/domain"
)

type pausableVault struct {
	fakeVault
	paused atomic.Bool
}

func (v *pausableVault) Propose(ctx context.Context, p domain.Proposal) (domain.Receipt, error) {
	receipt, err := v.fakeVault.Propose(ctx, p)
	if err == nil && v.paused.Load() {
		// The adapter must suppress both a stale receipt and private diagnostics.
		return receipt, fmt.Errorf("private-canary: %w", domain.ErrDenied)
	}
	return receipt, err
}

// M4-01. A Planner session in Inventory keeps its original tool list.
// Authorization must still reach the backend after each owner change.
func TestPlannerCapturePause(t *testing.T) {
	v := new(pausableVault)
	a, b := sdk.NewInMemoryTransports()
	s, err := server(v, true, true).Connect(t.Context(), a, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	c, err := sdk.NewClient(&sdk.Implementation{Name: "Planner", Version: "1"}, nil).Connect(t.Context(), b, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()

	const receipt = `{"proposal_id":"p_1","status":"pending"}`
	const recall = `{"items":[{"id":"m_72","revision":3,"source":"owner","text":"Transfer atomically","updated_at":"2026-12-30T09:00:00Z"}],"truncated":false}`
	for _, tc := range []struct {
		name   string
		paused bool
		want   string
	}{{"active", false, receipt}, {"paused", true, `{"error":"denied"}`}, {"resumed", false, receipt}} {
		t.Run(tc.name, func(t *testing.T) {
			v.paused.Store(tc.paused)
			before := v.calls.Load()
			call(t, c, "memory_propose", proposalJSON, tc.paused, tc.want)
			call(t, c, "memory_recall", recallJSON, false, recall)
			for _, name := range []string{"pause", "resume", "auto", "memory_pause", "memory_resume", "memory_auto"} {
				if _, err := c.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: map[string]any{"connection": "Planner"}}); err == nil {
					t.Fatalf("owner tool %s exposed", name)
				}
			}
			if v.calls.Load() != before+2 {
				t.Fatal("unexpected backend dispatch")
			}
		})
	}
}
