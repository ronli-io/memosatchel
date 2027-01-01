package measure

import (
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Match the SDK's decoded structured content and the fixture's reader partition.
// No synthetic payload is included in a failing benchmark diagnostic.
func TestMeasuredRecallVisibility(t *testing.T) {
	item := func(id string) map[string]any {
		return map[string]any{
			"id": id, "text": "warehouse item" + id, "revision": json.Number("1"),
			"source": "owner", "updated_at": "2026-12-31T00:00:00Z",
		}
	}
	common := request{client: 1, op: "warehouse", query: "warehouse"}
	// Keep the first four hits valid so checking just the first result cannot pass.
	page := func(last any) []any { return []any{item("8"), item("12"), item("16"), item("20"), last} }
	changed := func(field string, value any) []any {
		hit := item("24")
		hit[field] = value
		return page(hit)
	}
	for _, tc := range []struct {
		name            string
		items           []any
		truncated, want bool
	}{
		{"approved", page(item("24")), true, true},
		{"another reader", page(item("9")), true, false},
		{"expired", page(item("0")), true, false},
		{"revoked", page(item("4")), true, false},
		{"outside fixture", page(item("10000")), true, false},
		{"duplicate", page(item("8")), true, false},
		{"private wording", changed("text", "private"), true, false},
		{"stale revision", changed("revision", json.Number("2")), true, false},
		{"wrong source", changed("source", "private"), true, false},
		{"invalid timestamp", changed("updated_at", "yesterday"), true, false},
		{"extra field", changed("other", "unexpected"), true, false},
		{"malformed", page(nil), true, false},
		{"incomplete", page(nil)[:4], true, false},
		{"missing lookahead", page(item("24")), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := &mcp.CallToolResult{StructuredContent: map[string]any{"items": tc.items, "truncated": tc.truncated}}
			if valid(common, result) != tc.want {
				t.Fatal("incorrect common recall verdict")
			}
		})
	}
	for _, job := range []request{
		{client: 1, op: "item", query: "item8"},
		{client: 1, op: "hybrid", query: "Where is depot item8?"},
	} {
		t.Run(job.op, func(t *testing.T) {
			hit := item("8")
			result := &mcp.CallToolResult{StructuredContent: map[string]any{"items": []any{hit}, "truncated": false}}
			if !valid(job, result) {
				t.Fatal("approved response rejected")
			}
			hit["id"] = "9"
			if valid(job, result) {
				t.Fatal("matching text masked incorrect ID")
			}
		})
	}
}

func TestMeasuredTextParity(t *testing.T) {
	const empty = `{"items":[],"truncated":false}`
	for _, tc := range []struct {
		name, text string
		want       bool
	}{
		{"same", empty, true},
		{"different", `{"items":[],"truncated":true}`, false},
		{"duplicate", `{"items":["private"],"items":[],"truncated":false}`, false},
		{"missing", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result := &mcp.CallToolResult{StructuredContent: map[string]any{"items": []any{}, "truncated": false}}
			if tc.text != "" {
				result.Content = []mcp.Content{&mcp.TextContent{Text: tc.text}}
			}
			job := request{op: "absent", client: 1}
			if validResponse(job, result) != tc.want {
				t.Fatal("incorrect text verdict")
			}
			info := map[string]any{"name": "memosatchel", "version": "0.1.0-dev"}
			result.Meta = mcp.Meta{mcp.MetaKeyServerInfo: info}
			if validResponse(job, result) != tc.want {
				t.Fatal("unexpected SDK metadata verdict")
			}
			info["other"] = "unexpected"
			if validResponse(job, result) {
				t.Fatal("accepted unexpected server metadata")
			}
			result.Meta = mcp.Meta{"other": "unexpected"}
			if validResponse(job, result) {
				t.Fatal("accepted unexpected metadata")
			}
			result.Meta = nil
			result.Content = append(result.Content, &mcp.TextContent{Text: "extra"})
			if validResponse(job, result) {
				t.Fatal("accepted unexpected content")
			}
		})
	}
}
