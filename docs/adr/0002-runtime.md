# ADR 0002 • Local demonstration runtime

Accepted 2026-12-31

Use the origin module path. Pin the official MCP Go SDK (Apache-2.0 and legacy MIT) for protocol negotiation and mattn/go-sqlite3 (MIT) with system SQLCipher (BSD-3-Clause and SQLite public domain) via CGO for current engine patches. Avoid stale bundled cipher forks. Verify cipher and FTS at runtime. Native libraries require explicit build and distribution checks. Use macOS Keychain via native APIs for production-like local key custody and isolated volatile keys for test fixtures. Linux key storage remains a portability gate.

Keep owner actions in the foreground daemon's interactive input. A private Unix socket accepts scoped bearer requests from stdio bridges. This avoids a second admin service and prevents restart from automatically unlocking. Trust the owner account, protect token files and isolate hostile same-user software. No prior data to migrate. Treat this schema as disposable until versioned migration and recovery tests.

### Integration evidence

Driver connection hooks run after initialization pragmas. A hook-only key failed to reopen a populated vault. Supply the raw random key through the driver's in-memory SQLCipher URI at open, suppress driver diagnostics at the boundary and never log the URI. Verify cipher version, active status and schema before accepting the handle. Keep revision and grant checks in one transaction with the encrypted activity write. Use separate fixed FTS5 tables per recipient and verify candidate wording against the grant. A single global index would couple ranking to private data. Fixed scopes simplify this demonstration and require migration for dynamic connection provisioning.

The owner terminal uses OS login and Keychain trust. A scoped stdio bridge can call only proposal, recall and capability discovery. A proposal retry always returns its original pending receipt, including after a private decision. The demonstration has no recovery workflow. Require a new design and migration tests before retaining user data.
