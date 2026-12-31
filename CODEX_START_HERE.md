# MemoSatchel • First development assignment

Act as lead engineer. Implement milestone M0 and the complete M1 local demonstration in this checkout. Continue through verification and documentation. Do not stop at scaffolding. Preserve existing work. No publishing, production access, paid inference or live customer data.

1. Follow AGENTS.md and LLM.md. Check the working tree and toolchain. If given only the standalone handoff, materialize its repository files from the marked sections, supply the official unchanged AGPL-3.0-only LICENSE and initialize the documented checks first. Preserve any more recent project decisions.
2. Invoke sub-agents for the disjoint domain and adapter tasks in AGENTS.md. Share the agreed tool contract and case IDs. While they work, own encrypted storage, integration and release-demo wiring. If delegation is unavailable, follow the documented fallback and disclose it.
3. Start with failing acceptance tests from docs/PLAN.md. Demonstrate one real stdio round trip over encrypted storage. Implement the local owner flow, two isolated connections, corrections, revocation, filtered brief and a synthetic deployment history. Never downgrade to plaintext to get a green test.
4. Run the offline checks, Go tests, race checks, real integration tests and the benchmark. Have a fresh sub-agent review the integrated diff. Resolve findings and rerun affected tests. Record any genuine blockers and proceed with unaffected work.
5. Update the README with exact clean-install prerequisites, initialization, client configuration, demo commands, expected sanitized output, troubleshooting, reset and cleanup. Update CI, PRD traceability, status and changelog. Report evidence for each M1 case, reviewers, measured performance and remaining limitations. Leave a runnable local checkout. The next milestone is M2.

Read docs/PRD.md as a product specification. Future features in that document are roadmap items. Do not start managed infrastructure as part of M1.

**Handoff update, 2026-12-31.** The initial assignment above is historical. See [current status](docs/STATUS.md) before beginning M2.
