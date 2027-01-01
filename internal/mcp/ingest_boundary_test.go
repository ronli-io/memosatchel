package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// M4-02 through M4-05. Import, sync, archive and conflict controls are owner-only.
// Exercise the server used by stdio and the HTTP adapter with both scopes.
func TestIngestOwnerBoundary(t *testing.T) {
	v := new(fakeVault)
	client := connect(t, v, true, true)
	raw := ownerRPCSession(t, v)
	h := Streamable(v, true, true)
	const args = `{"path":"/fixture/path-canary.msnotes","input":"private-canary","evidence":"evidence-canary"}`
	leaked := func(s string) bool {
		return strings.Contains(s, "path-canary") || strings.Contains(s, "private-canary") || strings.Contains(s, "evidence-canary")
	}
	for _, command := range []string{
		"ingest", "ingest-confirm", "ingest-cancel", "import",
		"sync-status", "forget-suppression", "forget-confirm",
		"archive", "archive-confirm", "archive-read", "archive-link",
		"archive-remove", "archives", "archive-cancel",
		"conflicts", "resolve", "undo", "review-notes", "decide-note", "undo-confirm",
	} {
		t.Run(command, func(t *testing.T) {
			for _, name := range []string{command, "memory_" + strings.ReplaceAll(command, "-", "_")} {
				result, err := client.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: json.RawMessage(args)})
				if err == nil || result != nil || leaked(err.Error()) {
					t.Fatal("unexpected SDK response to owner tool")
				}
				w := postRPC(t, h, toolRPC(name, args), nil)
				var reply struct {
					Error  *struct{ Message string }
					Result json.RawMessage
				}
				if w.Code != http.StatusOK || leaked(w.Body.String()) || json.Unmarshal(w.Body.Bytes(), &reply) != nil ||
					reply.Error == nil || reply.Error.Message != "request rejected" || reply.Result != nil {
					t.Fatal("unexpected HTTP response to owner tool")
				}
			}
			for _, method := range []string{command, "owner/" + command} {
				body := `{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":` + args + `}`
				resp := raw(t, body)
				data, err := jsonrpc.EncodeMessage(resp)
				var rpcErr *jsonrpc.Error
				if err != nil || !errors.As(resp.Error, &rpcErr) || rpcErr.Code != jsonrpc.CodeMethodNotFound ||
					len(resp.Result) != 0 || leaked(string(data)) {
					t.Fatal("unexpected SDK response to owner RPC")
				}
				w := postRPC(t, h, body, nil)
				if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
					t.Fatal("owner RPC was not rejected cleanly")
				}
			}
			if v.calls.Load() != 0 {
				t.Fatal("owner operation reached backend")
			}
		})
	}
}

// A raw SDK connection exercises methods outside the typed client's tool API.
func ownerRPCSession(t *testing.T, v *fakeVault) func(*testing.T, string) *jsonrpc.Response {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	t.Cleanup(cancel)
	a, b := sdk.NewInMemoryTransports()
	s, err := server(v, true, true).Connect(ctx, a, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	c, err := b.Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	send := func(t *testing.T, body string) {
		msg, err := jsonrpc.DecodeMessage([]byte(body))
		if err != nil || c.Write(ctx, msg) != nil {
			t.Fatal("could not send synthetic request")
		}
	}
	call := func(t *testing.T, body string) *jsonrpc.Response {
		send(t, body)
		msg, err := c.Read(ctx)
		resp, ok := msg.(*jsonrpc.Response)
		if err != nil || !ok {
			t.Fatal("missing synthetic response")
		}
		return resp
	}
	if call(t, `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-11-25","capabilities":{},"clientInfo":{"name":"fixture","version":"1"}}}`).Error != nil {
		t.Fatal("SDK initialization failed")
	}
	send(t, `{"jsonrpc":"2.0","method":"notifications/initialized"}`)
	return call
}
