package mcp

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

const listRPC = `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`

func toolRPC(name, args string) string {
	return `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"` + name + `","arguments":` + args + `}}`
}

func postRPC(t *testing.T, h http.Handler, body string, change func(*http.Request)) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "https://vault.example/mcp", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("Mcp-Protocol-Version", "2025-11-25")
	if change != nil {
		change(req)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if header := w.Result().Header; header.Get("Mcp-Session-Id") != "" || header.Get("Cache-Control") != "no-store" {
		t.Fatal("unsafe response headers")
	}
	if strings.Contains(w.Body.String(), "private-canary") {
		t.Fatal("diagnostic leaked")
	}
	return w
}

func TestStreamableScopes(t *testing.T) {
	for _, tc := range []struct {
		name          string
		read, propose bool
	}{
		{"A", false, true}, {"B", true, false}, {"Planner", true, true}, {"denied", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := new(fakeVault)
			h := Streamable(v, tc.read, tc.propose)
			w := postRPC(t, h, listRPC, nil)
			if !tc.read && !tc.propose {
				if w.Code != 403 || v.calls.Load() != 0 {
					t.Fatal("empty scope authorized")
				}
				return
			}
			var response struct {
				Result struct{ Tools []struct{ Name string } }
			}
			if w.Code != 200 || w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &response) != nil {
				t.Fatalf("discovery failed: status %d", w.Code)
			}
			names := map[string]bool{"memory_recall": tc.read, "memory_propose": tc.propose}
			for _, tool := range response.Result.Tools {
				if !names[tool.Name] {
					t.Fatal("unexpected tool")
				}
				delete(names, tool.Name)
			}
			for _, missing := range names {
				if missing {
					t.Fatal("missing authorized tool")
				}
			}
			for _, op := range []struct {
				name, args, marker string
				allowed            bool
			}{
				{"memory_recall", recallJSON, "Transfer atomically", tc.read}, {"memory_propose", proposalJSON, "p_1", tc.propose}, {"memory_approve", "{}", "", false},
			} {
				before := v.calls.Load()
				w = postRPC(t, h, toolRPC(op.name, op.args), nil)
				if op.allowed {
					if w.Code != 200 || v.calls.Load() != before+1 || !strings.Contains(w.Body.String(), op.marker) {
						t.Fatalf("authorized %s failed, status %d", op.name, w.Code)
					}
				} else if v.calls.Load() != before || !strings.Contains(w.Body.String(), `"error"`) {
					t.Fatal("unauthorized tool accepted")
				}
			}
		})
	}
}

func TestStreamableTransportBoundary(t *testing.T) {
	valid := toolRPC("memory_recall", recallJSON)
	for _, tc := range []struct {
		name, body string
		change     func(*http.Request)
		status     int
	}{
		{"stream", valid, func(r *http.Request) { r.Method = http.MethodGet }, 405},
		{"delete", valid, func(r *http.Request) { r.Method = http.MethodDelete }, 405},
		{"admin", valid, func(r *http.Request) { r.URL.Path = "/admin" }, 404},
		{"query", valid, func(r *http.Request) { r.URL.RawQuery = "access_token=private-canary" }, 400},
		{"session", valid, func(r *http.Request) { r.Header.Set("Mcp-Session-Id", "private-canary") }, 400},
		{"resume", valid, func(r *http.Request) { r.Header.Set("Last-Event-ID", "private-canary") }, 400},
		{"media", valid, func(r *http.Request) { r.Header.Set("Content-Type", "text/plain") }, 415},
		{"oversize", valid + strings.Repeat(" ", 65536), func(r *http.Request) { r.ContentLength = -1 }, 413},
		{"tool notification", strings.Replace(valid, `"id":2,`, "", 1), nil, 400},
		{"batch", "[" + valid + "]", func(r *http.Request) { r.Header.Del("Mcp-Protocol-Version") }, 400},
		{"unknown", `{"jsonrpc":"2.0","id":1,"method":"private-canary"}`, nil, 400},
		{"subscription", `{"jsonrpc":"2.0","id":1,"method":"subscriptions/listen","params":{}}`, nil, 400},
		{"malformed", `{"private-canary"`, nil, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := new(fakeVault)
			w := postRPC(t, Streamable(v, true, true), tc.body, tc.change)
			if w.Code != tc.status || v.calls.Load() != 0 {
				t.Fatalf("unexpected status %d or backend dispatch", w.Code)
			}
		})
	}
}

func TestStreamableSanitizesErrors(t *testing.T) {
	v := &fakeVault{err: errors.New("private-canary")}
	h := Streamable(v, true, false)
	for _, tc := range []struct{ name, args, code string }{
		{"memory_recall", recallJSON, "unavailable"}, {"memory_recall", `{"query":"private-canary","owner":true}`, "invalid_input"}, {"private-canary", "{}", "error"},
	} {
		w := postRPC(t, h, toolRPC(tc.name, tc.args), nil)
		if !strings.Contains(w.Body.String(), tc.code) {
			t.Fatal("missing safe error")
		}
	}
	if v.calls.Load() != 1 {
		t.Fatal("unexpected backend count")
	}
}

type recorderTransport struct{ http.Handler }

func (h recorderTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		defer req.Body.Close()
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	response := w.Result()
	response.Request = req
	return response, nil
}

func TestStreamableSDK(t *testing.T) {
	v := new(fakeVault)
	transport := &sdk.StreamableClientTransport{
		Endpoint: "https://vault.example/mcp", DisableStandaloneSSE: true, MaxRetries: -1,
		HTTPClient: &http.Client{Transport: recorderTransport{Streamable(v, false, true)}},
	}
	c, err := sdk.NewClient(&sdk.Implementation{Name: "fixture", Version: "0.1.0"}, nil).Connect(t.Context(), transport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	list, err := c.ListTools(t.Context(), nil)
	if err != nil || len(list.Tools) != 1 || list.Tools[0].Name != "memory_propose" {
		t.Fatal("incorrect discovery")
	}
	call(t, c, "memory_propose", proposalJSON, false, `{"proposal_id":"p_1","status":"pending"}`)
}

func TestStreamableMissingBackend(t *testing.T) {
	if postRPC(t, Streamable(nil, true, true), listRPC, nil).Code != http.StatusForbidden {
		t.Fatal("missing backend authorized")
	}
}
