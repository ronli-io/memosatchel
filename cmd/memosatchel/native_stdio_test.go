package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"os/exec"
	"reflect"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestNativeSDKReply(t *testing.T) {
	const id = "ABCDEFGHIJKLMNOPQRST234567"
	const approved = "Transfers must be atomic."
	const item = `{"items":[{"id":"` + id + `","text":"Transfers must be atomic.","source":"owner","updated_at":"2026-12-31T00:00:00Z","revision":1}],"truncated":false}`
	const empty = `{"items":[],"truncated":false}`
	const denied = `{"error":"denied"}`
	const receipt = `{"proposal_id":"` + id + `","status":"pending"}`
	for _, tc := range []struct {
		name, structured, text, wording, code string
		isError, good                         bool
	}{
		{"approved", item, item, approved, "", false, true},
		{"extra structured field", strings.Replace(item, "{", `{"private":"pricing",`, 1), item, approved, "", false, false},
		{"extra text", item, item + " pricing", approved, "", false, false},
		{"wrong wording", item, item, "other", "", false, false},
		{"miss", empty, empty, "", "", false, true},
		{"hidden hit", item, item, "", "", false, false},
		{"denied", denied, denied, "", "denied", true, true},
		{"error mismatch", denied, item, "", "denied", true, false},
		{"not marked error", denied, denied, "", "denied", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := fakeNativeReply(t, tc.structured, tc.text, tc.isError)
			if nativeRecallOK(r, tc.wording, tc.code) != tc.good {
				t.Fatal("wrong recall verdict")
			}
		})
	}
	for _, tc := range []struct{ name, raw, want string }{
		{"pending", receipt, id},
		{"unsafe command", strings.Replace(receipt, id, `id\nquit`, 1), ""},
		{"not pending", strings.Replace(receipt, "pending", "accepted", 1), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if nativeReceiptID(fakeNativeReply(t, tc.raw, tc.raw, false)) != tc.want {
				t.Fatal("wrong receipt verdict")
			}
		})
	}
}

func fakeNativeReply(t *testing.T, structured, text string, failed bool) *mcp.CallToolResult {
	t.Helper()
	r := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}, IsError: failed}
	d := json.NewDecoder(strings.NewReader(structured))
	d.UseNumber()
	if d.Decode(&r.StructuredContent) != nil {
		t.Fatal("invalid test fixture")
	}
	return r
}

// Match the single canonical text block and the independently decoded SDK
// object. Checking only one representation could miss extra private fields.
func nativeReplyOK(r *mcp.CallToolResult, want any, failed bool) bool {
	if r == nil || r.IsError != failed || len(r.Content) != 1 || len(r.InputRequests) != 0 {
		return false
	}
	if len(r.Meta) != 0 {
		info, _ := r.Meta[mcp.MetaKeyServerInfo].(map[string]any)
		if len(r.Meta) != 1 || len(info) != 2 || info["name"] != "memosatchel" || info["version"] != "0.1.0-dev" {
			return false
		}
	}
	text, ok := r.Content[0].(*mcp.TextContent)
	if !ok || text == nil || text.Annotations != nil || len(text.Meta) != 0 {
		return false
	}
	data, err := json.Marshal(want)
	if err != nil || string(data) != text.Text {
		return false
	}
	d := json.NewDecoder(strings.NewReader(text.Text))
	d.UseNumber()
	var fields any
	return d.Decode(&fields) == nil && reflect.DeepEqual(fields, r.StructuredContent)
}

var nativeID = regexp.MustCompile(`^[A-Z2-7]{26}$`)

func nativeReceiptID(r *mcp.CallToolResult) string {
	if r == nil {
		return ""
	}
	fields, _ := r.StructuredContent.(map[string]any)
	id, _ := fields["proposal_id"].(string)
	// Only a fixture ID can become part of a terminal command.
	if !nativeID.MatchString(id) || !nativeReplyOK(r, domain.Receipt{ProposalID: id, Status: "pending"}, false) {
		return ""
	}
	return id
}

func nativeRecallOK(r *mcp.CallToolResult, wording, code string) bool {
	if code != "" {
		return wording == "" && nativeReplyOK(r, map[string]string{"error": code}, true)
	}
	if wording == "" {
		return nativeReplyOK(r, domain.Result{Items: []domain.Item{}}, false)
	}
	if r == nil {
		return false
	}
	var got domain.Result
	data, err := json.Marshal(r.StructuredContent)
	if err != nil || json.Unmarshal(data, &got) != nil || len(got.Items) != 1 || got.Truncated {
		return false
	}
	item := got.Items[0]
	stamp, err := time.Parse(time.RFC3339, item.UpdatedAt)
	return err == nil && stamp.UTC().Format(time.RFC3339) == item.UpdatedAt && nativeID.MatchString(item.ID) &&
		item.Text == wording && item.Revision == 1 && item.Source == "owner" && nativeReplyOK(r, got, false)
}

// Detect output without retaining or printing diagnostic bytes.
type nativeDiagnostics struct{ seen atomic.Bool }

func (d *nativeDiagnostics) Write(p []byte) (int, error) {
	if len(p) > 0 {
		d.seen.Store(true)
	}
	return len(p), nil
}

func nativeClient(t *testing.T, ctx context.Context, exe, dir, id, tool string) *mcp.ClientSession {
	t.Helper()
	cmd := exec.CommandContext(ctx, exe, "stdio", dir, id)
	// Only the owner needs the keyring session environment.
	cmd.Env = []string{"LANG=C"}
	var diagnostics nativeDiagnostics
	cmd.Stderr = &diagnostics
	c := mcp.NewClient(&mcp.Implementation{Name: "synthetic", Version: "1"}, &mcp.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
	s, err := c.Connect(ctx, &mcp.CommandTransport{Command: cmd, MaxLineLength: 64 << 10}, nil)
	if err != nil {
		t.Fatal("stdio connection failed")
	}
	t.Cleanup(func() {
		if s.Close() != nil {
			t.Error("stdio shutdown failed")
		}
		if diagnostics.seen.Load() {
			t.Error("unexpected adapter diagnostics")
		}
	})
	tools, err := s.ListTools(ctx, nil)
	if err != nil || tools == nil || tools.NextCursor != "" || len(tools.Tools) != 1 || tools.Tools[0] == nil || tools.Tools[0].Name != tool {
		t.Fatal("unexpected tool scope")
	}
	return s
}

func nativeProposal(t *testing.T, ctx context.Context, s *mcp.ClientSession) string {
	t.Helper()
	r, err := s.CallTool(ctx, &mcp.CallToolParams{Name: "memory_propose", Arguments: map[string]any{
		"text": "Transfers must be atomic. Pricing stays internal.", "kind": "decision", "idempotency_key": "inventory-1",
	}})
	id := nativeReceiptID(r)
	if err != nil || id == "" {
		t.Fatal("unexpected proposal receipt")
	}
	return id
}

func nativeRecall(t *testing.T, ctx context.Context, s *mcp.ClientSession, query, wantText, wantError string) {
	t.Helper()
	r, err := s.CallTool(ctx, &mcp.CallToolParams{Name: "memory_recall", Arguments: map[string]any{"query": query, "limit": 2}})
	if err != nil || !nativeRecallOK(r, wantText, wantError) {
		t.Fatal("unexpected recall response")
	}
}

func TestNativeDiagnostics(t *testing.T) {
	var diagnostics nativeDiagnostics
	for _, payload := range []string{"", "synthetic-marker", ""} {
		n, err := diagnostics.Write([]byte(payload))
		if err != nil || n != len(payload) {
			t.Fatal("diagnostic sink interrupted the adapter")
		}
		if payload != "" && !diagnostics.seen.Load() {
			t.Fatal("diagnostic went undetected")
		}
	}
	if !diagnostics.seen.Load() {
		t.Fatal("lost prior diagnostic")
	}
}
