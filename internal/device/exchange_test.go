package device

import (
	"context"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

type fakeClient struct {
	reply *sdk.CallToolResult
	name  string
}

func (f *fakeClient) CallTool(_ context.Context, p *sdk.CallToolParams) (*sdk.CallToolResult, error) {
	f.name = p.Name
	return f.reply, nil
}

func TestDeviceExchange(t *testing.T) {
	for _, tc := range []struct {
		op   string
		data any
		ok   bool
	}{
		{"search", map[string]any{"items": []any{}, "truncated": false}, true},
		{"search", map[string]any{}, false},
		{"search", map[string]any{"items": []any{map[string]any{"text": "incomplete"}}}, false},
		{"submit", map[string]any{"proposal_id": "sample", "status": "pending"}, true},
		{"submit", map[string]any{"proposal_id": "sample", "status": "approved"}, false},
		{"owner", nil, false},
	} {
		f := &fakeClient{reply: &sdk.CallToolResult{StructuredContent: tc.data}}
		_, err := Exchange(t.Context(), f, Request{Action: tc.op, Text: "sample", Nonce: "demo"})
		if (err == nil) != tc.ok || tc.op == "owner" && f.name != "" {
			t.Fatal(tc.op)
		}
	}
}
