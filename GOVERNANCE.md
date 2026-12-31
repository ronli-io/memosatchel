# Project governance

Maintainers oversee scope, review, releases and disclosure. Contributors propose changes through pull requests. Record architectural decisions in docs/adr. Document unresolved tradeoffs on the proposal and let maintainers record a reasoned decision. Require independent human review for changes to authorization, encryption, release identity or deployment policy. AI reviews supplement human review.

Before publishing, enable private vulnerability reporting, branch protection, required checks and secret scanning where available. Confirm the license, dependency notices and the private contact route. Before any deployment, implement the public ledger in docs/TRANSPARENCY.md. Never publish raw secrets or customer data.
