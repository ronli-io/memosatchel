# Official deployment policy

Every operator-managed environment is in scope, including previews and emergency rollbacks. The full contract is in [PRD section 10](PRD.md). No official deployments exist in this starter kit.

1. Publish sanitized start and outcome records with immutable identifiers. Keep failures and cancellations visible. Restrict events to an explicit schema.
2. Link each artifact to its source revision, provenance, dependency inventory and verification commands. Promote the same tested digest.
3. Reconcile intended versus observed state independently. Mark unknown or stale status explicitly. Mirror signed checkpoints separately.
4. Keep raw runtime logs, private topology, credentials and all customer data out of public systems. Independent installations do not report back.

M1 must use clearly labeled fixture data. Build provenance alone cannot establish which code served a specific request.

## Local M1 exercise

Run `bin/memosatchel history > bin/history.html`. The static snapshot uses a closed CSV fixture, separate observed and intended versions, and fragment links. Regenerate to reevaluate the ten-minute observation window. This demo has no signing keys, deployment integration, background refresh or network reporting.

## M3 signed rehearsal

Follow [the offline exercise](LEDGER.md) to create and verify a signed synthetic timeline. The exercise tests promotion failures, emergency retention, reconciliation and observer freshness. Public hosting, independent evidence and monitoring remain open.
