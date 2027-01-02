# Delivery and acceptance plan

## Phase one • Owner-hosted devices

| Case | Required result |
| --- | --- |
| DEV-01 | Bind one device credential to one live connection. Reject a replaced credential, pause, lock and revocation. Keep submissions under manual review. |
| DEV-02 | Preview a restricted key entry and a strict MCP client configuration. Never install keys or start a listener. |
| DEV-03 | Demonstrate an encrypted two-client handoff with approval, recall, correction, reapproval and revocation. Test physical devices and real clients separately after human review. |

See the [device guide](DEVICES.md). This route uses an existing SSH service. M3-06 remains closed for HTTPS cloud connectors.

## Phase one • Local Mac handoff

Prioritize an inspectable source build and a small local workflow. Keep cloud-hosted connectors, managed services, extended pilots and advanced desktop workflows in phase two. Existing CLI features remain available. The [manual checklist](DESKTOP.md#before-anyone-relies-on-this) and [readiness gates](READINESS.md) still apply.

| Case | Required result |
| --- | --- |
| DESK-01 | Search current private records as owner, page results and show live recipients. Locked views deny access. |
| DESK-02 | Build and move the native app with licenses, encrypted storage and a scoped stdio helper. Check both executables without Keychain. |
| DESK-03 | Exercise temporary practice, private approval, explicit grants, recipient preview, correction, withdrawal and lock. Verify a separate saved session with an injected synthetic key. Require human review for native owner access. |

## Product introduction

| Case | Required result |
| --- | --- |
| HOME-01 | Open index.html offline on desktop and mobile. Demonstrate limited disclosure, lock, unlock, revocation and reset with fixed examples. No vault, assistant, analytics or network requests on load. |
| HOME-02 | From a prepared macOS checkout, run the synthetic M1 handoff through a Finder launcher. Require TestDemo to run and pass before reporting success. |

## M0 • Foundation

Check toolchain and OS key store support. Choose a maintained MCP SDK and SQLCipher driver with FTS5. Pin versions. Document OS packages, compatibility, licenses and build flags. Derive Go module path from the actual remote. If none exists use an explicit local development module path and document the rename. Keep one module. Proposed paths are cmd/memosatchel, internal/domain, internal/app, internal/storage, internal/mcp and internal/owner. Extend CI to cover Go before merging code.

## M1 • First local demonstration

Use a temporary directory, a synthetic Inventory space and two actual stdio client processes A and B. Give A proposal rights and B read access only. The owner has a separate local admin channel. Run cases in isolation with a deterministic clock where needed.

| Case | Required result |
| --- | --- |
| M1-01 • R1 | Create, unlock and restart a real encrypted vault. Restart is locked. Wrong key fails. Verify encrypted full-text search and inspect database, journals and logs for a synthetic marker. |
| M1-02 • R4 | A proposes an atomic transfer rule. Retry returns the same proposal. Changed payload under the same key conflicts. B cannot propose or see pending content. |
| M1-03 • R2–R5 | Owner approves private text with a shorter version for B. B finds only the short version. Search for private pricing and a second project's matching keyword returns no hidden results or counts. |
| M1-04 • R6 | A correction invalidates the previous grant. Reapproval reveals only the new wording. Stale edits conflict. Expiry and revocation affect the next request. |
| M1-05 • R7–R9 | Before revocation preview B's brief and compare with copied bytes using a fake clipboard. After revocation deny recall and preview. Logs contain only content-free events. |
| M1-06 • Release demo | Generate static local history from schema-checked synthetic events. Include success, rollback, partial and failed attempts. Reject unexpected fields. Show stale state when observations stop. No outbound traffic. |
| M1-07 • Evidence | Run the PRD §7 local benchmark. Record samples, p50/p95/p99, errors, fixture seed, OS and hardware. Label deviations. No remote latency claims. |

Exit requires real tests, review, README instructions reproduced from a fresh checkout and a status update. Identify incomplete requirements explicitly. M1 is a demonstration, not a production release.

## Beyond M1

- **M2 • Local alpha.** Complete R1–R9 locally, including recovery, export/import, expiry, owner deletion, activity UI, clean offline install and the retrieval evaluation. Test supported client versions. Publish only when authorized.
- **M3 • Owner-hosted beta.** Complete remote OAuth and the transparency controls in PRD §10 before any official rollout.
- **M4 • Extended pilot.** Deliver opt-in capture, one import adapter, sync checkpoints, archives, conflict review and hybrid recall. Run the consent-based study.
- **M5 • Managed evaluation.** Demonstrate the confidentiality, operating cost and always-on requirements in PRD §11 before any managed launch.

## Progress • 2026-12-31

M0 and M1-01 through M1-07 implemented on macOS. See [case evidence](STATUS.md) and [benchmark deviations](BENCHMARK.md). M1-07 requires measurement. The eight-worker median target remains open. M2 began with isolated recovery and permission reset tests.

## M2 • Local acceptance matrix

| Case | Local gate |
| --- | --- |
| M2-01 · R1 | Restore encrypted history into a new Keychain-backed vault. Reject unrelated keys, damaged archives and missing recovery material. |
| M2-02 · R2 | Separate project and personal spaces. Preserve revision source, kind, time and expiry. Enforce unique optional keys per space. |
| M2-03 · R3 | Start private. Bind approved wording and searchable labels to a recipient and live revision. |
| M2-04 · R4 | Stage, edit, approve atomically or reject. Authorize targeted edits twice. Constrain automatic private preferences to explicit opt-in. |
| M2-05 · R5 | Return pins and bounded authorized matches. At least 90 top-five hits on 100 labeled questions, zero forbidden items. |
| M2-06 · R6 | Invalidate grants after correction. Test stale edits, expiry, withdrawal, concurrent lock and deletion across indexes and history. |
| M2-07 · R7 | Inspect versions, page through content-free activity, prune after 30 days. |
| M2-08 · R8 | Compare exact copied bytes, export only with acknowledgement and import private history with fresh identifiers. |
| M2-09 · R9 | Configure and test named scopes. Prove edit, recall, revocation and unavailable responses with SDK clients. |
| M2-10 · delivery | Relocate an offline macOS build. Exercise the real encrypted workload and report deviations. |

See [the handoff](STATUS.md) for evidence, environment limits and next work. Remote authorization remains M3.

M2-01 and M2-08 [backup capacity checks](LINUX.md#backup-capacity-checks) exercise independent write failures, cleanup and restore after retry. The [late failure tests](RECOVERY.md#backup-could-not-be-finalized) inject sync and close errors on both outputs. Physical power loss remains unverified.

M2-01 [Linux CLI recovery](LINUX.md#encrypted-cli-recovery) verifies encrypted transfer across keyring sessions and fresh approval for a reused reader name. The [fresh keyring test](LINUX.md#recovery-with-a-fresh-keyring) requires a restart with inaccessible recovery inputs. Physical recovery and desktop verification remain open.

M2-09 [Linux terminal and stdio rehearsal](LINUX.md#owner-and-stdio-rehearsal) covers the built executable across disposable login keyring sessions. Keep independent human review, desktop verification and external assistant smoke tests separate.

## M3 • Owner-hosted beta acceptance matrix

| Case | Gate |
| --- | --- |
| M3-01 · R9 | Verify pinned issuer, client, subject, resource, expiry and scopes. Bind a single owner-selected connection and recheck live rights. |
| M3-02 · R9 | Exercise stateless MCP discovery and tools over HTTPS with bounded requests, no owner routes and sanitized errors. |
| M3-03 · R3, R6, R9 | Exercise SDK discovery, authorization code with S256 PKCE, encrypted recall, withdrawal and revocation offline. Measure local cost. |
| M3-04 · §10 | Verify signed fixture manifests, evidence and artifact digests. Block unsigned or substituted bytes and record the reason. |
| M3-05 · §10 | Rehearse publication gates, failed and partial attempts, rollback, mismatch and stale inventory in a verifiable timeline. |
| M3-06a · R9 offline | Preview the requested scope ceiling and live grant count in the owner terminal. Require review for new OAuth proposals. Test disconnect and denial of owner operations. |
| M3-06 · live gates | Obtain human security review. Verify real owner-hosted setup, consent, scope preview, disconnect, independent always-on operation, provider clients, outbound isolation and all operational §10 requirements. |

M3-01 through M3-05 and M3-06a are synthetic prerequisites. Keep the beta closed while M3-06 is outstanding. Follow [the handoff](STATUS.md) and [ADR 0004](adr/0004-remote-boundary.md).

## M4 • Extended pilot acceptance matrix

Independent local work can proceed while M3-06 remains gated. No live pilot or hosted access follows from passing these cases.

| Case | Gate |
| --- | --- |
| M4-01 · Local capture | Explain the exact allowlist and connection scope before opt-in. Pause submissions and approvals across sessions and restart. Preserve recall. Resume in manual mode. |
| M4-02 · Historical import | Preview one bounded versioned synthetic export with date range, counts, rejects, estimated time and archive setting. Cancel cleanly and import privately. |
| M4-03 · Incremental sync | Verify stable source IDs, revision markers, checkpoints, retry safety, missed items and deletion suppression with repeated rescans. |
| M4-04 · Archives | Require independent encrypted archive opt-in, retention and retrieval rights. Test removal with and without derived facts. |
| M4-05 · Conflicts | Review competing evidence, preserve owner corrections and test undo and deletion. |
| M4-06 · Retrieval | Evaluate hybrid recall against authorized fixtures, leakage tests and the local latency budget. |
| M4-07 · Pilot | Rehearse the [draft protocol](PILOT.md) offline. Run the consent-based study only after applicable human review, with provider limitations and withdrawal recorded. |

M4-02 uses [Notes v1](NOTES.md). The local adapter preserves original facts and source dates. M4-03 adds [manual rescans](NOTES.md#rescan-the-same-source), accepting consecutive revisions without overwriting local corrections.

M4-04 uses [owner-only transcript archives](ARCHIVES.md) with explicit evidence links. The owner grants a one-time terminal read. No assistant receives a transcript retrieval tool.

M4-05 adds [owner conflict review and undo](OWNER.md#review-conflicts-and-undo) and [file decisions](NOTES.md#review-conflicting-notes). M4-06 compares literal retrieval with [bounded local expansion](adr/0011-local-recall.md). Review the [latency and quality evidence](BENCHMARK.md) before the gated M4-07 pilot.

M4-06 latency follow-up uses [direct grant lookup](adr/0012-grant-postings.md). Check [local measurements](BENCHMARK.md) separately from reference-host validation. The [schema 8 upgrade rehearsal](BENCHMARK.md#schema-8-upgrade-rehearsal) covers local migration costs and restart integrity. The live pilot remains gated.

The [capacity failure rehearsal](BENCHMARK.md#capacity-failure-and-retry) checks rollback, lock state and successful retry for a database page limit. The [interruption rehearsal](BENCHMARK.md#interrupted-upgrade) covers process exit on both sides of commit and [owner restart](adr/0013-owner-restart.md). The [isolated Linux checks](OFFLINE.md#isolated-linux-checks) exercise kernel capacity errors on a separate tmpfs and repeat the handoff without external routes. Hardware faults and power loss remain unverified. Track the remaining [validation and approvals](READINESS.md).

M1-07 and M4-06 [single-run checks](BENCHMARK.md#single-run-validation) validate both worker counts and report the four measured latency targets separately. Retain hardware and storage evidence alongside the raw report.

For M4-06 use the [query breakdown](BENCHMARK.md#recall-by-query-class) to distinguish common-query service cost from time waiting behind other calls. Keep the aggregate recall budget and verify response correctness before interpreting timings.

M4-06 [ranked posting checks](adr/0014-ranked-posting-checks.md) require independent human review of the grant enforcement path. Compare [healthy and deliberately stale queries](BENCHMARK.md#ranked-posting-checks) separately and repeat on reference hardware.

M4-06 [paired Linux measurements](BENCHMARK.md#paired-linux-recall) compare queries within each runner. The reference SSD and wider-use [readiness checks](READINESS.md) remain open.

M2-01 and M2-09 [Linux owner experiment](LINUX.md) uses [GNOME Keyring](adr/0015-linux-keyring.md). Require independent human review and a separate desktop rehearsal. Key store management stays outside all MCP tools. Continue to verify the untagged fail-closed build.
