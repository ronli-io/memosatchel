package mcp

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// M2-09. Neither tool may advertise vault key selectors or accept one
// alongside an otherwise valid request, even with both model scopes.
func TestOwnerKeyBoundary(t *testing.T) {
	v := new(fakeVault)
	c := connect(t, v, true, true)
	h := Streamable(v, true, true)
	list, err := c.ListTools(t.Context(), nil)
	if err != nil || len(list.Tools) != 2 {
		t.Fatal("unexpected key management surface")
	}
	for _, tool := range list.Tools {
		var schema struct {
			Properties map[string]json.RawMessage
		}
		data, err := json.Marshal(tool.InputSchema)
		if err != nil || json.Unmarshal(data, &schema) != nil || len(schema.Properties) == 0 {
			t.Fatal("missing input schema")
		}
		args := recallJSON
		if tool.Name == "memory_propose" {
			args = proposalJSON
		} else if tool.Name != "memory_recall" {
			t.Fatal("unexpected tool")
		}
		for _, field := range []string{"vault_id", "account", "vault_key", "keyring", "secret_service"} {
			t.Run(tool.Name+"/"+field, func(t *testing.T) {
				if _, ok := schema.Properties[field]; ok {
					t.Fatal("owner field advertised")
				}
				input := strings.TrimSuffix(args, "}") + `,"` + field + `":"private-canary"}`
				call(t, c, tool.Name, input, true, `{"error":"invalid_input"}`)
				w := postRPC(t, h, toolRPC(tool.Name, input), nil)
				if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "invalid_input") {
					t.Fatal("expected sanitized rejection")
				}
			})
		}
	}
	for _, name := range []string{"memory_new_key", "memory_load_key", "memory_delete_key"} {
		t.Run(name, func(t *testing.T) {
			const args = `{"account":"private-canary"}`
			result, err := c.CallTool(t.Context(), &sdk.CallToolParams{Name: name, Arguments: json.RawMessage(args)})
			if err == nil || result != nil || strings.Contains(err.Error(), "private-canary") {
				t.Fatal("expected sanitized key operation denial")
			}
			w := postRPC(t, h, toolRPC(name, args), nil)
			if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "request rejected") {
				t.Fatal("expected HTTP key operation denial")
			}
		})
	}
	if v.calls.Load() != 0 {
		t.Fatal("owner key operations reached the model backend")
	}
}
