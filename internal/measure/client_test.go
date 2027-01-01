package measure

import (
	"encoding/json"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestValidateResponses(t *testing.T) {
	for _, tc := range []struct {
		op     string
		fields map[string]any
		ok     bool
	}{
		{"item", map[string]any{"items": []any{map[string]any{"text": "warehouse item42", "id": "42", "revision": json.Number("1"), "source": "owner", "updated_at": "2026-12-31T00:00:00Z"}}, "truncated": false}, true},
		{"hybrid", map[string]any{"items": []any{map[string]any{"text": "warehouse item42", "id": "42", "revision": json.Number("1"), "source": "owner", "updated_at": "2026-12-31T00:00:00Z"}}, "truncated": false}, true},
		{"hybrid", map[string]any{"items": []any{map[string]any{"text": "warehouse item43"}}, "truncated": false}, false},
		{"hybrid", map[string]any{"items": []any{}, "truncated": false}, false},
		{"warehouse", map[string]any{"items": []any{}, "truncated": false}, false},
		{"absent", map[string]any{"items": []any{}, "truncated": false}, true},
		{"expiredonly", map[string]any{"items": []any{}, "truncated": true}, false},
		{"revokedonly", map[string]any{"items": []any{"bad"}, "truncated": false}, false},
		{"propose", map[string]any{"proposal_id": "p", "status": "pending"}, true},
		{"propose", map[string]any{"status": "pending"}, false},
		{"absent", nil, false},
	} {
		t.Run(tc.op, func(t *testing.T) {
			job := request{client: 3, op: tc.op, query: "item42"}
			if tc.op == "hybrid" {
				job.query = "Where is depot item42?"
			}
			result := &mcp.CallToolResult{StructuredContent: tc.fields}
			if valid(job, result) != tc.ok {
				t.Error("incorrect response classification")
			}
			result.IsError = true
			if valid(job, result) {
				t.Error("tool error counted as success")
			}
		})
	}
}
