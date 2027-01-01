package remote

import (
	"crypto/ed25519"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPausePreservesOAuthRecall(t *testing.T) {
	v, _, key := newResource(t)
	p := policy()
	p.Propose = true
	h, e := New(v, p, key.Public().(ed25519.PublicKey))
	if e != nil {
		t.Fatal(e)
	}
	id, e := v.AddRecord("Inventory", "decision", "", "privatecanary", 0)
	if e != nil || v.Share(id, 1, "B", "atomic transfer", 0, false) != nil {
		t.Fatal("grant")
	}
	both := signedScope(t, key, resource, "memory:recall memory:propose")
	writer := signedScope(t, key, resource, "memory:propose")
	const list = `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
	const recall = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"memory_recall","arguments":{"query":"atomic"}}}`
	const propose = `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"memory_propose","arguments":{"text":"example","kind":"fact","idempotency_key":"paused"}}}`
	check := func(token, body string, code int, want, absent string) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, resource, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Mcp-Protocol-Version", "2025-11-25")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code || !strings.Contains(w.Body.String(), want) || strings.Contains(w.Body.String(), absent) {
			t.Fatalf("unexpected scope or response, HTTP %d", w.Code)
		}
	}
	if v.SetPaused("B", true) != nil {
		t.Fatal("pause")
	}
	check(both, list, 200, "memory_recall", "memory_propose")
	check(both, recall, 200, "atomic transfer", "privatecanary")
	check(both, propose, 200, "request rejected", "proposal_id")
	check(writer, list, 403, "", "memory_recall")
	if pending, e := v.Inbox(); e != nil || len(pending) != 0 {
		t.Fatal("staged during pause")
	}
	if v.SetPaused("B", false) != nil {
		t.Fatal("resume")
	}
	check(both, list, 200, "memory_propose", "privatecanary")
	if v.Revoke("B") != nil {
		t.Fatal("revoke")
	}
	check(both, recall, 403, "", "atomic transfer")
}
