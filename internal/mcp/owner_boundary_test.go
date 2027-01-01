package mcp

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

// M3-06a. Even the combined scope has no owner authority. postRPC checks
// that the synthetic argument never appears in diagnostics.
func TestStreamableDeniesOwnerCommands(t *testing.T) {
	const args = `{"connection":"private-canary"}`
	for _, command := range []string{
		"remote-preview", "connect", "test", "revoke", "auto", "grant",
		"unshare", "inspect", "approve-batch", "delete", "export", "unlock",
	} {
		t.Run(command, func(t *testing.T) {
			v := new(fakeVault)
			h := Streamable(v, true, true)
			for _, name := range []string{command, "memory_" + strings.ReplaceAll(command, "-", "_")} {
				w := postRPC(t, h, toolRPC(name, args), nil)
				var reply struct {
					Error  *struct{ Message string }
					Result json.RawMessage
				}
				if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &reply) != nil ||
					reply.Error == nil || reply.Error.Message != "request rejected" || reply.Result != nil {
					t.Fatalf("expected sanitized denial for tool %s", name)
				}
			}
			for _, method := range []string{command, "owner/" + command} {
				body := `{"jsonrpc":"2.0","id":1,"method":"` + method + `","params":` + args + `}`
				w := postRPC(t, h, body, nil)
				if w.Code != http.StatusBadRequest || w.Body.Len() != 0 {
					t.Fatalf("expected transport denial for method %s", method)
				}
			}
			if v.calls.Load() != 0 {
				t.Fatal("owner command reached backend")
			}
		})
	}
}
