package remote

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

const issuer = "https://auth.example"
const resource = "https://vault.example/mcp"

func policy() domain.RemotePolicy {
	return domain.RemotePolicy{Issuer: issuer, Resource: resource, Subject: "owner", ClientID: "planner", ConnectionID: "B", Read: true}
}
func signed(t *testing.T, key ed25519.PrivateKey, aud string) string {
	return signedScope(t, key, aud, "memory:recall")
}
func signedScope(t *testing.T, key ed25519.PrivateKey, aud, scope string) string {
	t.Helper()
	now := time.Now()
	token := jwt.NewWithClaims(jwt.SigningMethodEdDSA, jwt.MapClaims{"iss": issuer, "aud": aud, "client_id": "planner", "scope": scope, "sub": "owner", "iat": now.Unix(), "exp": now.Add(time.Minute).Unix(), "jti": rand.Text()})
	token.Header["typ"] = "at+jwt"
	raw, e := token.SignedString(key)
	if e != nil {
		t.Fatal("fixture signing")
	}
	return raw
}
func TestWrongAudience(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	r := httptest.NewRequest(http.MethodPost, resource, nil)
	_, e := verifier(policy(), pub)(t.Context(), signed(t, key, "https://other.example/mcp"), r)
	if e == nil {
		t.Fatal("accepted wrong audience")
	}
}

func newResource(t *testing.T) (*app.Vault, http.Handler, ed25519.PrivateKey) {
	t.Helper()
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("fixture permissions")
	}
	v := app.New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if e := v.CreateEmpty(key); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(v.Lock)
	if e := v.AddConnection("B", "Inventory", "both", 0); e != nil {
		t.Fatal(e)
	}
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	h, e := New(v, policy(), pub)
	if e != nil {
		t.Fatal(e)
	}
	return v, h, priv
}

func TestBoundary(t *testing.T) {
	v, h, key := newResource(t)
	_, untrusted, _ := ed25519.GenerateKey(rand.Reader)
	good := signed(t, key, resource)
	for _, tc := range []struct {
		name, token string
		status      int
	}{
		{"missing", "", 401}, {"wrong audience", signed(t, key, issuer), 401}, {"untrusted", signed(t, untrusted, resource), 401}, {"local", "local-canary", 401},
		{"duplicate", good, 401}, {"foreign origin", good, 403}, {"host", good, 403}, {"insecure", good, 403}, {"query", good, 403}, {"admin", good, 404}, {"read", good, 200}, {"revoked", good, 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, resource, strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`))
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Accept", "application/json, text/event-stream")
			r.Header.Set("Mcp-Protocol-Version", "2025-11-25")
			if tc.token != "" {
				r.Header.Set("Authorization", "Bearer "+tc.token)
			}
			switch tc.name {
			case "duplicate":
				r.Header.Add("Authorization", "another")
			case "foreign origin":
				r.Header.Set("Origin", issuer)
			case "host":
				r.Host = "evil.example"
			case "insecure":
				r.TLS = nil
			case "query":
				r.URL.RawQuery = "access_token=canary"
			case "admin":
				r.URL.Path = "/admin"
			case "revoked":
				if e := v.Revoke("B"); e != nil {
					t.Fatal(e)
				}
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			if w.Code != tc.status || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("unexpected HTTP status or caching %d", w.Code)
			}
			if tc.token != "" && strings.Contains(w.Body.String(), tc.token) {
				t.Fatal("diagnostic leak")
			}
			if tc.name == "read" && (!strings.Contains(w.Body.String(), "memory_recall") || strings.Contains(w.Body.String(), "memory_propose")) {
				t.Fatal("scope widening")
			}
		})
	}
}

func TestProposalCannotBorrowRecall(t *testing.T) {
	v, _, key := newResource(t)
	p := policy()
	p.Propose = true
	h, e := New(v, p, key.Public().(ed25519.PublicKey))
	id, err := v.AddRecord("Inventory", "decision", "", "privatecanary", 0)
	if e != nil || err != nil || v.Share(id, 1, "B", "atomic transfer", 0, false) != nil {
		t.Fatal("fixture")
	}
	for _, tc := range []struct {
		scope string
		ok    bool
	}{{"memory:propose", false}, {"memory:recall memory:propose", true}} {
		body := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"memory_propose","arguments":{"kind":"decision","text":"transfer policy update","idempotency_key":"update","target_id":%q,"expected_revision":1}}}`, id)
		r := httptest.NewRequest(http.MethodPost, resource, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Mcp-Protocol-Version", "2025-11-25")
		r.Header.Set("Authorization", "Bearer "+signedScope(t, key, resource, tc.scope))
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 200 || strings.Contains(w.Body.String(), "proposal_id") != tc.ok {
			t.Errorf("unexpected edit result for %s", tc.scope)
		}
	}
}

func TestPreviewMatchesResource(t *testing.T) {
	v, _, key := newResource(t)
	p := policy()
	p.Propose = true
	preview, e := v.PreviewRemote("B", "both")
	if e != nil || v.Auto("B", true) != nil {
		t.Fatal("fixture")
	}
	h, e := New(v, p, key.Public().(ed25519.PublicKey))
	if e != nil {
		t.Fatal("resource")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "https://vault.example"+metadataPath, nil))
	var meta struct {
		Scopes []string `json:"scopes_supported"`
	}
	if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &meta) != nil || !slices.Equal(meta.Scopes, preview.Scopes) {
		t.Fatal("scope mismatch")
	}
	token := signedScope(t, key, resource, "memory:propose")
	submit := func(nonce string) int {
		body := fmt.Sprintf(`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"memory_propose","arguments":{"kind":"preference","text":"Use metric units.","idempotency_key":%q}}}`, nonce)
		r := httptest.NewRequest(http.MethodPost, resource, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("Mcp-Protocol-Version", "2025-11-25")
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	if submit("first") != 200 || submit("first") != 200 {
		t.Fatal("submit")
	}
	pending, e := v.Inbox()
	if e != nil || len(pending) != 1 {
		t.Fatal("review or retry")
	}
	if v.Revoke("B") != nil || submit("next") != 403 {
		t.Fatal("disconnect")
	}
	if _, e := v.Approve(pending[0].ID, "", "", 0, false); e == nil {
		t.Fatal("approval after disconnect")
	}
}
