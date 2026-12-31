# ADR 0004 • Offline OAuth resource boundary

Proposed for security review • 2026-12-31

Model the vault as an OAuth resource server. An owner-selected authorization server handles end-user authentication, authorization code issuance and mandatory S256 PKCE. Pre-register each client. Advertise the pinned issuer with [MCP protected resource discovery](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization). Exercise discovery and exchange with the maintained Go SDK and a synthetic issuer in tests. Do not run a homegrown authorization server.

Use github.com/golang-jwt/jwt/v5 v5.3.1 (MIT, already in the SDK module graph) to verify a constrained [access-token profile](https://www.rfc-editor.org/rfc/rfc9068.html) with an owner-pinned Ed25519 public key. Avoid untrusted key URLs and online lookup. Require an exact subject, client, issuer, singleton audience and an explicit scope subset, five-minute maximum life and token ID. A trusted local binding selects a single connection at construction. Scopes can only narrow local rights. Never derive a credential path from remote claims or pass a bearer token to the vault. Recheck the connection at discovery and on each tool call. Revoke the local connection to disconnect immediately. Rotate pinned keys by reconstructing the handler. No migration of stored vault data.

Keep the handler stateless and deny untrusted origins. Only owner-terminated HTTPS is eligible. The repository forbids new remote listeners, publishing jobs and production access. No public routes, deployment or persistent issuer configuration are enabled. An independent human review, live provider checks, separate host, reviewed key lifecycle and release controls are required before using this boundary outside tests.
