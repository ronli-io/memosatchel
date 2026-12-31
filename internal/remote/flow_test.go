package remote

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"log/slog"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/auth"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"golang.org/x/oauth2"
)

// Carry HTTP/1.1 over authenticated TLS entirely in memory. No DNS, sockets
// or system trust store participate in the exercise.
func pipeClient(t *testing.T, handler http.Handler) *http.Client {
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	cert := &x509.Certificate{SerialNumber: big.NewInt(1), DNSNames: []string{"auth.example", "vault.example"}, NotBefore: time.Now().Add(-time.Minute), NotAfter: time.Now().Add(time.Hour)}
	der, err := x509.CreateCertificate(rand.Reader, cert, cert, pub, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	cfg := &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}}
	tr := &http.Transport{DialTLSContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}
		a, b := net.Pipe()
		go func() {
			defer b.Close()
			conn := tls.Server(b, cfg)
			reader := bufio.NewReader(conn)
			for {
				r, err := http.ReadRequest(reader)
				if err != nil {
					return
				}
				state := conn.ConnectionState()
				r.TLS = &state
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, r)
				r.Body.Close()
				resp := w.Result()
				resp.ContentLength = int64(w.Body.Len())
				err = resp.Write(conn)
				resp.Body.Close()
				if err != nil {
					return
				}
			}
		}()
		return tls.Client(a, &tls.Config{ServerName: host, RootCAs: pool}), nil
	}}
	t.Cleanup(tr.CloseIdleConnections)
	return &http.Client{Transport: tr, Timeout: 5 * time.Second}
}

func TestOAuthFlow(t *testing.T) {
	v, h, key := newResource(t)
	id, e := v.AddRecord("Inventory", "decision", "", "privatecanary", 0)
	if e != nil || v.Share(id, 1, "B", "atomic transfer", 0, false) != nil {
		t.Fatal("fixture")
	}
	const redirect = "https://client.example/cb"
	code := rand.Text()
	token := signed(t, key, resource)
	var challenge atomic.Value
	var exchanged, discovered atomic.Bool
	client := pipeClient(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host == "vault.example" {
			if r.URL.Path == metadataPath {
				discovered.Store(true)
			}
			h.ServeHTTP(w, r)
			return
		}
		if r.Host != "auth.example" || r.Header.Get("Authorization") != "" {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/.well-known/oauth-authorization-server":
			json.NewEncoder(w).Encode(map[string]any{"issuer": issuer, "authorization_endpoint": issuer + "/authorize", "token_endpoint": issuer + "/token", "response_types_supported": []string{"code"}, "grant_types_supported": []string{"authorization_code"}, "code_challenge_methods_supported": []string{"S256"}, "token_endpoint_auth_methods_supported": []string{"none"}, "authorization_response_iss_parameter_supported": true})
		case "/token":
			if r.Method != "POST" || r.ParseForm() != nil || r.PostForm.Get("code") != code || r.PostForm.Get("client_id") != "planner" || r.PostForm.Get("redirect_uri") != redirect || r.PostForm.Get("resource") != resource || r.PostForm.Get("grant_type") != "authorization_code" || oauth2.S256ChallengeFromVerifier(r.PostForm.Get("code_verifier")) != challenge.Load() || exchanged.Swap(true) {
				w.WriteHeader(400)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"access_token": token, "token_type": "Bearer", "expires_in": 60})
		default:
			w.WriteHeader(404)
		}
	}))
	oauth, e := auth.NewAuthorizationCodeHandler(&auth.AuthorizationCodeHandlerConfig{PreregisteredClient: &oauthex.ClientCredentials{ClientID: "planner", Issuer: issuer}, RedirectURL: redirect, Client: client, AuthorizationCodeFetcher: func(_ context.Context, args *auth.AuthorizationArgs) (*auth.AuthorizationResult, error) {
		u, e := url.Parse(args.URL)
		if e != nil {
			return nil, errors.New("URL")
		}
		q := u.Query()
		if u.Scheme+"://"+u.Host+u.Path != issuer+"/authorize" || q.Get("resource") != resource || q.Get("response_type") != "code" || q.Get("client_id") != "planner" || q.Get("redirect_uri") != redirect || q.Get("scope") != "memory:recall" || q.Get("state") == "" || q.Get("code_challenge_method") != "S256" || len(q.Get("code_challenge")) != 43 {
			return nil, errors.New("authorization parameters")
		}
		challenge.Store(q.Get("code_challenge"))
		return &auth.AuthorizationResult{Code: code, State: q.Get("state"), Iss: issuer}, nil
	}})
	if e != nil {
		t.Fatal("OAuth configuration")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	c := sdk.NewClient(&sdk.Implementation{Name: "fixture", Version: "1"}, &sdk.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
	start := time.Now()
	session, e := c.Connect(ctx, &sdk.StreamableClientTransport{Endpoint: resource, HTTPClient: client, OAuthHandler: oauth, DisableStandaloneSSE: true, MaxRetries: -1}, nil)
	if e != nil {
		t.Fatalf("connect %T discovery=%t authorization=%t exchange=%t", e, discovered.Load(), challenge.Load() != nil, exchanged.Load())
	}
	defer session.Close()
	tools, e := session.ListTools(ctx, nil)
	if e != nil || len(tools.Tools) != 1 || tools.Tools[0].Name != "memory_recall" || !discovered.Load() || !exchanged.Load() {
		t.Fatal("discovery or grant")
	}
	setup := time.Since(start)
	recall := func(want bool) {
		t.Helper()
		result, e := session.CallTool(ctx, &sdk.CallToolParams{Name: "memory_recall", Arguments: map[string]any{"query": "atomic"}})
		if e != nil || result.IsError {
			t.Fatal("recall")
		}
		data, _ := json.Marshal(result)
		items, ok := result.StructuredContent.(map[string]any)
		rows, valid := items["items"].([]any)
		if !ok || !valid || strings.Contains(string(data), "privatecanary") || want && (len(rows) != 1 || !strings.Contains(string(data), "atomic transfer")) || !want && len(rows) != 0 {
			t.Fatal("unexpected disclosure or missing result")
		}
	}
	for range 20 {
		recall(true)
	}
	samples := make([]time.Duration, 200)
	for i := range samples {
		start := time.Now()
		recall(true)
		samples[i] = time.Since(start)
	}
	slices.Sort(samples)
	t.Logf("in-memory TLS setup %v, 200 recalls p50 %v p95 %v p99 %v", setup, samples[99], samples[189], samples[197])
	if v.Unshare(id, "B") != nil {
		t.Fatal("withdrawal")
	}
	recall(false)
	if v.Revoke("B") != nil {
		t.Fatal("revocation")
	}
	if _, e := session.ListTools(ctx, nil); e == nil {
		t.Fatal("revoked session")
	}
}
