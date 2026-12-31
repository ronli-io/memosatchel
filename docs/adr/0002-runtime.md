# ADR 0002 • Local demonstration runtime

Accepted 2026-12-31

Use the origin module path. Pin the official MCP Go SDK (Apache-2.0 and legacy MIT) for protocol negotiation and mattn/go-sqlite3 (MIT) with system SQLCipher (BSD-3-Clause and SQLite public domain) via CGO for current engine patches. Avoid stale bundled cipher forks. Verify cipher and FTS at runtime. Native libraries require explicit build and distribution checks. Use macOS Keychain via native APIs for production-like local key custody and isolated volatile keys for test fixtures. Linux key storage remains a portability gate.

Keep owner actions in the foreground daemon's interactive input. A private Unix socket accepts scoped bearer requests from stdio bridges. This avoids a second admin service and prevents restart from automatically unlocking. Trust the owner account, protect token files and isolate hostile same-user software. No prior data to migrate. Treat this schema as disposable until versioned migration and recovery tests.
