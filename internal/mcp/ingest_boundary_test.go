package mcp

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// M4-02 and M4-03. Import, sync status and suppression controls are owner-only.
// Exercise the server used by stdio and the HTTP adapter with both scopes.
func TestIngestOwnerBoundary(t *testing.T) {
	v := new(fakeVault)
	client := connect(t, v, true, true)
	h := Streamable(v, true, true)
	const args = `{"path":"/fixture/path-canary.msnotes","input":"private-canary"}`
	leaked := func(s string) bool {
		return strings.Contains(s, "path-canary") || strings.Contains(s, "private-canary")
	}
	for _, command := range []string{
		"ingest", "ingest-confirm", "ingest-cancel", "import",
		"sync-status", "forget-suppression", "forget-confirm",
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
