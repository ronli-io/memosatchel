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

Device setup uses the already pinned golang.org/x/crypto/ssh (BSD-3-Clause) to parse public keys and for an isolated encrypted test fixture. The actual transport uses system OpenSSH, which is not bundled. Review both the host configuration and client updates.

The native Mac app uses system SwiftUI, AppKit and Foundation. The private builder includes Go runtime and linked module license texts and available notices alongside native license copies. Independent distribution review remains required.

The Go runtime uses a BSD-style license. macOS Security and CoreFoundation frameworks provide local Keychain access. Homebrew packages are system inputs outside go.sum. Validate versions and encryption after upgrades. govulncheck and Gitleaks run only as development tools. No native package or application binary is redistributed in this tree.

The optional Linux test image uses the official Go Debian trixie image, Debian build tools, Tcl (permissive Tcl license) and OpenSSL 3 (Apache-2.0). It builds SQLCipher 4.22.0 from a checksum-verified archive. These are local test inputs only. Image builds require network access and trust Debian package signatures. Runtime tests disable external networking and run unprivileged. Do not publish the image.

The optional Linux `libsecret` build dynamically links libsecret-1 and GLib/GIO (LGPL-2.1-or-later) for native Secret Service access. The disconnected test image additionally uses Debian packages for GNOME Keyring and D-Bus under their respective upstream licenses. No Go module or bundled desktop service is added. Keep native packages patched. The session bus, login collection, account and desktop service are trusted. Same-user programs may read unlocked items. Never run the isolated service harness against a personal account.
