# ADR 0006 • Connection-wide capture pause

Proposed for human review • 2026-12-31

The local MCP bridge identifies a connection. It has no trustworthy per-conversation identity. Apply a pause to every session sharing that credential. Avoid session IDs supplied by models and in-memory flags that disappear on restart. Turning automatic capture off alone still accepts pending proposals.

Store a pause bit in the encrypted connections table. Check it under the same vault lock as submission and approval. Keep recall independent. Proposals accepted before the pause stay in the inbox. The owner may reject them at any time. Resume permits manual review and submissions. It never reactivates automatic capture. A client can resubmit material after resume. The vault cannot control a provider's queue or history.

Schema 3 adds the bit and clears legacy automatic settings once. This costs a fresh local opt-in per source. Keep the four existing exact preferences. Show them from the same list the domain uses and require confirmation in the next terminal command. An alternative was to preserve earlier opt-ins, which lacked the session disclosure. No change to portable snapshots. Preserve a protected pre-upgrade copy for rollback.
