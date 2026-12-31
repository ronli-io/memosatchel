# Dependency notices

Module versions and checksums live in go.mod and go.sum. Consult each pinned module's LICENSE in the Go module cache. Retain upstream license texts and applicable notices when distributing binaries. Independent distribution review remains pending.

| Component | License and purpose |
| --- | --- |
| modelcontextprotocol/go-sdk | Apache-2.0 with legacy MIT contributions, SDK stdio, Streamable HTTP, OAuth and client |
| golang-jwt/jwt/v5 | MIT, pinned Ed25519 access token verification |
| google/jsonschema-go | MIT, closed tool input validation |
| mattn/go-sqlite3 | MIT, CGO database driver using external symbols |
| segmentio/asm and segmentio/encoding | MIT, transitive SDK dependencies |
| yosida95/uritemplate/v3 | BSD-3-Clause, URI templates |
| filippo.io/age and filippo.io/hpke | BSD-3-Clause, age backup encryption and library dependencies |
| golang.org/x/crypto, golang.org/x/oauth2, sync, sys, time | BSD-3-Clause, Go libraries including S256 PKCE verification in tests |
| SQLCipher and SQLite | BSD-3-Clause and SQLite public domain, external encrypted engine with FTS5 |
| OpenSSL 4 | Apache-2.0, native dependency of Homebrew SQLCipher |

The Go runtime uses a BSD-style license. macOS Security and CoreFoundation frameworks provide local Keychain access. Homebrew packages are system inputs outside go.sum. Validate versions and encryption after upgrades. govulncheck and Gitleaks run only as development tools. No native package or application binary is redistributed in this tree.
