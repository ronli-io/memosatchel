# ADR 0005 • Separate local capture from remote proposals

Proposed for human security review • 2026-12-31

A connection can serve both the stdio bridge and the offline OAuth handler. Inheriting the local automatic preference rule would let a newly bound client create a private record without review. Requiring owners to turn the rule off during setup would leave a gap if it were enabled later.

Select manual review at the scoped application boundary for every new proposal. Only the local path can opt into capture. Preserve retry semantics and existing records. No migration or new credential is needed. A shared connection still shares its retry namespace and revocation. Use dedicated connections for future provider tests.

Show the owner the maximum requested scopes and count of active grants using one local snapshot. Reuse the resource's scope calculation. Avoid storing hypothetical policies, issuer identities or consent. Live issuer and client selection, consent, security review and operating controls remain open under M3-06.
