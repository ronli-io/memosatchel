# ADR 0001 • Local-first modular application

Accepted for the initial milestone • 2026-12-30

The first test is whether two assistants can safely exchange a decision on one owner-controlled device. Use one Go module, encrypted SQLite with validated FTS5, a local owner interface and thin MCP adapters. Keep policy tests independent of storage. Run retrieval without generative inference.

A hosted database would simplify mobile access but expands the initial trust boundary. A dedicated vector service adds operations before relevance is measured. Defer both. Local access stops when the owner device is offline. Revisit the decision after the two-client demo and a measured retrieval-quality baseline.
