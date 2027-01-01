// Package remote builds an OAuth protected resource without opening a socket.
package remote

import (
	"context"
	"crypto/ed25519"
	"crypto/tls"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/mcp"
)

const metadataPath = "/.well-known/oauth-protected-resource/mcp"

type claims struct {
	jwt.RegisteredClaims
	ClientID string `json:"client_id"`
	Scope    string `json:"scope"`
}

func verifier(p domain.RemotePolicy, key ed25519.PublicKey) auth.TokenVerifier {
	pinned := slices.Clone(key)
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"EdDSA"}), jwt.WithStrictDecoding(), jwt.WithExpirationRequired(), jwt.WithIssuedAt(), jwt.WithIssuer(p.Issuer), jwt.WithAudience(p.Resource))
	return func(_ context.Context, raw string, _ *http.Request) (*auth.TokenInfo, error) {
		if len(raw) > 8192 {
			return nil, auth.ErrInvalidToken
		}
		var c claims
		token, e := parser.ParseWithClaims(raw, &c, func(t *jwt.Token) (any, error) {
			if t.Header["typ"] != "at+jwt" || t.Header["crit"] != nil {
				return nil, auth.ErrInvalidToken
			}
			return pinned, nil
		})
		// The SDK includes verifier errors in the response. Never pass parser
		// diagnostics, user identifiers, or original credentials through.
		if e != nil || !token.Valid || c.IssuedAt == nil || c.ExpiresAt == nil || strings.TrimSpace(c.ID) == "" {
			return nil, auth.ErrInvalidToken
		}
		a := domain.AccessClaims{Issuer: c.Issuer, Subject: c.Subject, ClientID: c.ClientID, Audience: c.Audience, Scope: c.Scope, IssuedAt: c.IssuedAt.Time, Expires: c.ExpiresAt.Time}
		if _, _, e = p.Authorize(a, time.Now()); e != nil {
			return nil, auth.ErrInvalidToken
		}
		return &auth.TokenInfo{Scopes: strings.Fields(c.Scope), Expiration: a.Expires, UserID: p.ConnectionID}, nil
	}
}

// New binds one preregistered OAuth client to one local connection. The caller
// must supply a trusted policy and issuer key, never values from a request.
func New(v *app.Vault, p domain.RemotePolicy, key ed25519.PublicKey) (http.Handler, error) {
	if v == nil || p.Validate() != nil || len(key) != ed25519.PublicKeySize {
		return nil, domain.ErrInvalid
	}
	b, e := v.Bind(p.ConnectionID)
	if e != nil {
		return nil, e
	}
	read, write, _, e := b.Scope()
	if e != nil {
		return nil, e
	}
	scopes, e := domain.RemoteScopes(p.Read, p.Propose, read, write)
	if e != nil {
		return nil, e
	}
	u, _ := url.Parse(p.Resource)
	origin := "https://" + u.Host
	metadata := auth.ProtectedResourceMetadataHandler(&oauthex.ProtectedResourceMetadata{Resource: p.Resource, AuthorizationServers: []string{p.Issuer}, ScopesSupported: scopes, BearerMethodsSupported: []string{"header"}})
	middleware := auth.RequireBearerToken(verifier(p, key), &auth.RequireBearerTokenOptions{ResourceMetadataURL: origin + metadataPath})
	protected := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info := auth.TokenInfoFromContext(r.Context())
		read, write, paused, e := b.Scope()
		if e != nil && !errors.Is(e, domain.ErrDenied) {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		allowRead, allowWrite := slices.Contains(info.Scopes, "memory:recall"), slices.Contains(info.Scopes, "memory:propose")
		// A paused writer keeps only recall already granted by both the
		// signed token and the live connection. Never upgrade a writer-only token.
		if paused && allowRead && read {
			allowWrite = false
		}
		if !time.Now().Before(info.Expiration) || e != nil || allowRead && !read || allowWrite && !write {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		ctx, cancel := context.WithDeadline(r.Context(), info.Expiration)
		defer cancel()
		clean := r.Clone(ctx)
		clean.Header.Del("Authorization")
		mcp.Streamable(b.Scoped(allowRead, allowWrite, info.Expiration), allowRead, allowWrite).ServeHTTP(w, clean)
	}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		origins := r.Header.Values("Origin")
		if r.TLS == nil || !r.TLS.HandshakeComplete || r.TLS.Version < tls.VersionTLS12 || r.Host != u.Host || r.URL.RawQuery != "" || r.URL.ForceQuery || r.URL.RawPath != "" || len(origins) > 1 || len(origins) == 1 && origins[0] != origin {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		switch r.URL.Path {
		case metadataPath:
			metadata.ServeHTTP(w, r)
		case "/mcp":
			if len(r.Header.Values("Authorization")) > 1 {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			protected.ServeHTTP(w, r)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}), nil
}
