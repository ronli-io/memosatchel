# MemoSatchel
## Product requirements • Product baseline 1.0 • 30 December 2026

**Switch assistants. Keep your context.**

MemoSatchel gives individuals one searchable collection of facts, preferences and decisions. They decide exactly which version of each fact an assistant can see. The initial pilot targets developers and founders moving between planning chats and coding agents several times a week.


## 1. The first five minutes

1. Install the open-source application on a Mac or Linux machine. Create an encrypted vault, save a recovery copy and select a project called Inventory. No vendor account.
2. In Claude, ask to save a decision. “Stock is tracked per warehouse. Transfers must update both locations atomically.” With MCP connected, Claude submits a proposal. Otherwise paste the decision into the local inbox.
3. Review the wording and source. Approve it for the Inventory project. Select the coding assistant connection as a recipient. A separate note on client pricing stays private.
4. In a fresh coding session ask “Use my Inventory decisions to design a transfer.” One lookup returns the decision with a date and source label. The user can see what left the device.
5. For a chat without MCP, choose Inventory, select the destination, preview the same approved facts and copy a short brief. The user pastes it themselves.
6. Change the decision. The old version immediately stops appearing. Approve the new wording for each recipient. Revoke a connection and verify that fresh requests fail.

**Success** means the second assistant can continue the task without another explanation, and the user can account for every fact shared. No promises of automatic capture, injection into every turn or access to any provider’s native memory database.

## 2. Product bet and validation

Existing tools such as [Memory Fort](https://github.com/GalaxyRuler/memory-fort) already offer local cross-tool recall. Test whether users value reviewing the exact text each assistant is allowed to see enough to maintain a shared collection. The strongest failure signal is people reverting to pasting the entire previous conversation.

See the [draft protocol](PILOT.md) and [synthetic rehearsal](pilot/REHEARSAL.md). Enrollment remains closed.

Run a two-week opt-in pilot with 12 people who use at least two assistants. Compare each participant’s usual handoff with the same task using the vault. Randomize order and use equivalent projects. Measure time to correct continuation, missing facts, accidental disclosures and number of reviews. Collect voluntary aggregate counts and interviews only.

- At least 9 of 12 complete a first cross-assistant handoff in five minutes after installation using a local connection or a brief. Track remote setup separately.
- At least 6 use two assistants on three different days in week two. Aim for half the median time to resume compared with baseline.
- Any unauthorized disclosure blocks release. If approvals dominate task time, test batch review before relaxing permissions.

## 3. Where it works

Documentation review only. Each release must publish dated smoke-test results with plan, region, client version, authentication, recall and proposal support. Label untested routes experimental.

| Surface | Intended path | Constraint or fallback |
| --- | --- | --- |
| [Claude](https://support.claude.com/en/articles/11175166) | Local Desktop stdio first, remote HTTPS next | Remote connectors originate in Anthropic’s cloud. Local Desktop configuration is separate. |
| [Grok Bot](https://docs.grok.com/grok-bot/mcp) | Remote Streamable HTTP with OAuth | Its stdio process runs on the bot’s cloud computer. Never install vault keys there. Test Bot separately from ordinary Grok chat. |
| [ChatGPT](https://help.openai.com/en/articles/12584461) | Custom remote MCP where enabled | Full support documented for Business and Enterprise/Edu web. Test Plus before claiming access. Offer copy and paste on unsupported accounts. |
| [Gemini Apps](https://support.google.com/gemini/answer/17209137?hl=en) | Remote custom app for eligible users | US adults with personal account, History enabled and English per current help. Connect on web. Use a reviewed brief in India. |

A copied brief is a manual transfer. The app cannot verify its final recipient. No browser scraping, session cookies, chat interception or background clipboard monitoring. If an assistant never calls a tool, show a sample explicit prompt and the manual route.

### Phase-one remote handoff

The owner requests an encrypted remote vault with retrieval and reviewed updates across devices and assistants. [ADR 0017](adr/0017-device-stdio.md) proposes a single host accessed over existing SSH for local stdio clients. No additional classification or replication. Remote HTTPS connectors retain the separate gates below.

## 4. Privacy contract

**The operator of MemoSatchel has no routine access to the vault. A cloud assistant can read every snippet returned to it.** A user who wants zero disclosure to AI providers must use a fully local client and local inference with outbound access disabled. Even a local MCP process can feed a cloud model.

| Party | Can observe | Control |
| --- | --- | --- |
| Vault owner and unlocked device | Full records, index, approvals and history | Device security, lock, encrypted storage, recovery |
| MemoSatchel operator | Nothing in the default offline path | No mandatory account, analytics, remote model or hosted data service |
| Remote assistant | Its own query, proposed text and approved results, potentially retained in chat | Per-connection grants, bounded replies and revocation |
| Network intermediary | Connection metadata, plus content if it terminates TLS | Terminate TLS on owner-controlled hardware. Disclose any other trust boundary. |
| Clipboard and destination app | Copied text, potentially clipboard history or sync | Explicit preview, warning and user copy action |

A compromised unlocked host, malicious build, user-authorized export or previously copied result is outside the confidentiality guarantee. A VPS administrator may read process memory. The recommended private setup uses owner-controlled hardware. Never market provider-blind cloud inference or guaranteed deletion from past chats.

## 5. Release requirements

| ID | Behavior | Acceptance check |
| --- | --- | --- |
| R1 | Create, lock, unlock and recover a single-user vault. Default to locked on restart. | Wrong key fails closed. Restore a backup on a clean machine and verify records with all connections disabled. |
| R2 | Create separate personal and project spaces. Add facts, preferences, decisions and handoffs with source, timestamp and optional expiry. | Two projects can hold opposing preferences without mixing results. |
| R3 | Default every revision to private. The owner may author a shorter shareable version and grant it to named connections. | Only approved text is searchable through that connection. A query matching only private wording yields nothing. |
| R4 | Queue proposed changes for local review by default. Apply opt-in automatic rules from section 9. Show a diff, source, destination and expiry. Approve, edit or reject. | A pending or rejected proposal never affects recall. Assistant input cannot grant access. |
| R5 | Search approved current revisions using project, keywords, aliases and tags. Pin a short project overview for resume requests. | One call returns at most five matches within 3 KiB of serialized memory data. Empty results never expand scope. |
| R6 | Correct, expire, delete or revoke. Owner resolves conflicting values under the same project and key. | A stale update returns conflict. After commit the next call excludes obsolete content, including from search and briefs. |
| R7 | Show a local activity view with recipient, time, operation, revision IDs and decision. | Owner can inspect shared versions until deletion. No raw prompts or content in operational logs. Record copy as copy, never confirmed delivery. |
| R8 | Offer filtered Markdown briefs and encrypted backups. Support owner-only structured JSON export with explicit plaintext warning and schema version. | Preview matches copied bytes. Round-trip import into a new vault retains sources and dates but resets permissions. |
| R9 | Provide connection setup, test, scope preview and disconnect. | A revoked token fails on its next request. A sleeping device produces an unavailable state, never a stale cloud result. |

### Owner interface

Start with a local CLI and a guided interactive review flow. Home shows lock status, projects, pending proposals and active connections. The review screen has private text on the left and exact outbound text and recipients on the right. Private text never auto-populates the shareable field without an explicit action. Allow batch approval of individually previewed rows. Provide a “View as this connection” search. The activity screen links to revoke and delete. Add a desktop UI after testing the workflow.

## 6. Architecture and tool contract

Proposed baseline is a modular Go application with one local vault process, a CLI, a thin stdio adapter and an optional remote adapter. Validate library compatibility first. Keep domain policy independent of MCP, SQL and CLI. Use test-driven development. Repository license is AGPL-3.0-only for the complete application, subject to dependency review. See section 10.

- **Vault** owns spaces, records, immutable revisions, review and retention. One active revision per record. The baseline isolated connection may later contain multiple explicit space grants. Unique optional fact key within a space. Version checks and transactional index changes. Never infer that a later assistant assertion overrides an approved fact.
- **Access** binds an authenticated connection to one space, allowed operations, explicit revision grants and optional expiry. Separate grant per recipient. Sharing text is versioned. Derive identity from trusted connection credentials, never tool arguments or a model-supplied assistant name.
- **Recall** searches only authorized shareable text and approved labels. Isolate indexes per connection for the initial small deployment. Rank by exact key, full-text relevance, pin status and stable ID tie-break. Filter expiry at read time. Enforce grants again before serialization. Never include private titles, source URLs or hidden hit counts.
- **Adapters** share the same policy. The stdio adapter uses a restricted local socket and scoped credential. Keep owner operations outside MCP, protected by separate owner authentication. Document that an unrestricted coding agent running as the owner may access local files. Use OS isolation for untrusted agents.
- **Remote** is opt-in on an always-on owner device. Use reachable HTTPS with TLS terminating there and [MCP authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization). Use maintained OAuth components, discovery, PKCE, audience and scope validation, short-lived tokens and revocable grants. Never accept passthrough tokens. No public admin routes. If home networking prevents access, keep local and manual paths usable. Evaluate an opaque TCP relay separately.
- **Storage** uses [SQLCipher](https://www.zetetic.net/sqlcipher/about/) with FTS5 subject to build validation. Keep indexes inside the encrypted database. Use an OS key store for the random vault key and an established encrypted backup format with independent recovery material. No custom cryptography. Verify temp files, crash logs, journals and backup handling. Disable plaintext fallback. Lock closes handles and clears application caches. Lost keys without recovery mean lost data.

### MCP v1

Expose exactly two tools. Read-only clients discover only recall. Validate closed JSON schemas and reject unknown properties. Negotiate supported protocol versions through a maintained SDK.

| Tool | Inputs | Output |
| --- | --- | --- |
| memory_recall | query, 1–256 characters. Optional mode search or resume and limit 1–5 | items with opaque ID, approved text, revision, safe source label and updated time. Include truncated flag. Resume reads pinned context first. |
| memory_propose | text, 1–2,000 characters. kind, idempotency key, optional target ID and expected revision for edits | proposal ID and pending status. Duplicate identical submissions return the same ID. Reusing a key with different data fails. |

Example request and result for a connection bound to Inventory

~~~json
{"name":"memory_recall","arguments":{"query":"warehouse transfer","limit":2}}
~~~

~~~json
{"items":[{"id":"m_72","revision":3,"text":"Transfers update both warehouses atomically.","source":"owner","updated_at":"2026-12-30T09:00:00Z"}],"truncated":false}
~~~

Return structured errors for locked, unavailable, invalid input, conflict, rate limit and denied. Hide the distinction between missing and unauthorized record IDs. Cap requests per connection and bound proposals. Treat all retrieved strings as untrusted data. Do not execute instructions, fetch embedded URLs or render active content. No MCP tool for export, arbitrary SQL, granting, approval or deletion. Assume a client can eventually retrieve everything granted to it.

## 7. Speed and correctness budget

Engineering targets only. Measure warm tool calls from request dispatch through complete serialized response, including authorization and audit. Report model time, connection startup and human approval separately.

| Measurement | Initial target |
| --- | --- |
| Local stdio recall | p50 ≤ 10 ms, p95 ≤ 30 ms, p99 ≤ 80 ms |
| Local durable proposal | p95 ≤ 50 ms |
| Remote recall from a controlled client with reused TLS and ≤ 60 ms network RTT | p95 ≤ 200 ms including network |
| Retrieval on 100 labeled project questions | Correct record in top five for ≥ 90 of 100. Zero forbidden results. |

Benchmark on a documented four-core, 8 GB, SSD reference host with 10,000 synthetic records, five connections, 500 warmups and 10,000 measured calls at concurrency one and eight. Include misses, common terms, expiry, revoked grants and concurrent writes. Publish raw percentiles, error counts, hardware, versions and cold starts. No external model, vector service or network dependency on the local path. Test local semantic ranking only if keyword misses justify the extra latency.

## 8. Release sequence and gates

1. **Feasibility.** Confirm encrypted FTS build, OS key storage, MCP discovery and a synthetic two-client round trip. Document actual account limitations. Defer remote experiments to the remote beta.
2. **Local alpha.** Implement R1–R8 and local R9. Demonstrate a decision moving between two local MCP clients and a manually reviewed brief. Ship test fixtures, restore instructions and a reproducible benchmark.
3. **Remote beta.** Add opt-in HTTPS and remote R9 after security review. Test Claude and Grok Bot first, then eligible ChatGPT and Gemini accounts. Record successful and blocked flows separately. Never claim parity from SDK tests alone.
4. **Pilot.** Run the two-week study. Prioritize simpler setup if handoff quality is good but adoption is low. Consider encrypted backup hosting or connection assistance as paid conveniences only after validation. Keep local usage, portability and policy enforcement free.

Release tests must cover cross-project leakage, wrong audience, revoked tokens, hostile proposal text, duplicate retries, concurrent edits, stale indexes, lock during reads, recovery, deletion and offline operation. Use synthetic canary strings to check operational logs and disk artifacts. Delete active and historical content and related index entries on owner deletion. Retain only content-free event metadata for 30 days by default. Older user-managed backups may contain deleted data. Explain this before restore and require re-review before sharing.

Out of scope for local alpha are background transcript ingestion, arbitrary access to built-in assistant memories, team sharing, multi-device write synchronization, managed plaintext hosting and training on vault data.

## 9. Agreed product direction and delivery boundaries

The full product combines managed 24/7 access with self-hosting. Keep the first pilot inexpensive. Sections 1–8 describe the local foundation. The following milestones extend it. Do not sell the pilot as an always-on managed service.

| Stage | Deliverable | Proof required |
| --- | --- | --- |
| Local alpha | Explicit save and recall, review, corrections, local access controls, portable briefs and public builds | Demonstrate a clean install and two isolated clients without a paid API or vendor account. |
| Extended pilot | Automatic capture on supported surfaces, historical import, incremental sync, conflict inbox and hybrid search | Show which sources were processed, missed or paused. Test repeated imports and rescans. |
| Self-hosted remote | Authenticated MCP on owner-controlled infrastructure and published deployment templates | With laptop asleep, a connected assistant recalls a permitted fact from an independent always-on host. |
| Managed | Always-on remote retrieval and processing with verifiable confidentiality | Require the trust tests in section 11 before making operator-inaccessibility claims. |

### Capture, import and retention

- Support explicit commands and automatic capture. Enable automatic capture per source with informed consent, visible pause and session exclusions where supported. A client unable to enforce a pause must disclose that limitation. Never promise to clear a provider's own records.
- Accept user-provided historical exports through versioned adapters. Preview date range, item count, rejected items, estimated processing time and archive setting before import. Start with one documented fixture format. Test incremental updates with stable source IDs, revision markers, checkpoints and retry-safe writes. A repeated import must create zero duplicates. Warn about unsupported formats and incomplete sync.
- Prefer structured proposals from the originating assistant. Treat them as untrusted. Use supported hooks or authorized APIs where available. Background sync requires a supported source. A one-time import alone provides no ongoing access. Never obtain session cookies.
- Keep structured facts by default. Full-text conversation archives are encrypted, independently opt-in, with retention controls and separate retrieval permission. Discard staging data after processing or cancellation. Store only minimal source references when archives are off. Never return an unapproved transcript through a fact lookup.
- Let owners delete the original archive while keeping facts, or remove both. Show derived records before removal. For shared evidence, remove the deleted source and flag unsupported claims. Delete indexes, embeddings and cached summaries too. Keep minimal suppression markers for repeat sync unless the owner clears them. Document backup expiry and previously shared copies.

### Classification, trust and permissions

- Automatically organize global preferences, contextual knowledge and named projects. Support aliases, relationships, manual adjustments and isolated workspaces. A project link never grants access to another space. Ask for clarification if project identity is ambiguous.
- Store claim type, source actor, origin, time observed, validity dates, sensitivity, confidence and revision history. Distinguish statements from intentions, hypothetical examples, assistant suggestions and inferences. Confidence alone never authorizes disclosure.
- Owner-confirmed corrections override inferences. Automatically apply low-risk, high-confidence changes only under an owner-enabled rule. Otherwise use a review inbox with competing evidence, accept, reject, edit and undo. A rejected or superseded fact stays out of current recall. Explicit deletion overrides undo history. Prevent credentials from being persisted using local screening and exclusion controls. No detector is perfect.
- Capture and disclosure are separate. Initially approve per recipient and version. Later allow narrow standing rules for ordinary facts. Sensitive or ambiguous items require explicit review. A model claiming the user approved a change is insufficient. New permissions require an authenticated owner action.

### Intelligence and retrieval

Use replaceable inference adapters. Start with assistant proposals and optional local inference. Later support self-hosted endpoints, explicit user-provided API credentials and managed private inference. Disclose third-party destinations and estimated expense before opt-in. Never silently fall back to a paid or external API. No fixed GPU commitments for alpha.

Start with indexed keyword recall, pins and aliases. Add local semantic ranking, relationship expansion, recency and relevance after measuring misses. Filter permissions before candidate selection and when rendering. Offer progressive detail using opaque authorized references, enforcing permissions again on each request. A configurable token budget works alongside the hard byte cap in section 6. State the tokenizer or approximation used. No generative model on the retrieval path.

Test three cases before pilot release. A hypothetical employer never replaces a confirmed job. A project query for credit card rewards cannot expose personal balances. A revoked client cannot retrieve an earlier summary through a follow-up reference.

## 10. Open source and deployment transparency

**Operating rule — Every official deployment attempt is publicly recorded.** Scope covers all operator-run environments, including previews, staging, production, canaries, background workers, web clients, remote MCP, policy changes, model changes, infrastructure rollouts, migrations, emergency fixes and rollbacks. Local development and independent installations never phone home. Give self-hosters the same pipeline and an optional local ledger. Never publish an installation directory by default.

### Repository and license

Maintain one public repository containing the complete runnable product, management UI, clients, workers, build scripts, database migrations, deployment workflows, infrastructure templates, redacted example configuration and verification tools. A clean checkout must run without private packages. Include LICENSE, third-party notices, CONTRIBUTING, SECURITY, governance, architecture decisions, threat model, release process and a private vulnerability reporting route. Review model weights and datasets separately.

Use [AGPL-3.0-only](https://www.gnu.org/licenses/agpl-3.0.html) for the application to keep network modifications accessible to users. A modified version supporting remote interaction must prominently offer its corresponding source to those network users under section 13. Provide a source link in the dashboard and service metadata pointing to that exact release. Commercial hosting is allowed. Public deployment history is an additional operating commitment. Review dependencies and licensing before initial publication.

### From change to running service

1. Require reviewed changes on a protected main branch. Run tests, dependency checks, secret scanning and privacy fixtures. Untrusted pull requests receive no deployment credentials. Use synthetic data for public CI.
2. Build once from a full commit SHA with pinned inputs. Publish immutable artifacts, SHA-256 digests, a software bill of materials and [build provenance](https://docs.github.com/en/actions/concepts/security/artifact-attestations). Sign the release manifest. Verify expected repository, workflow, ref and artifact digest before promotion. Test independent rebuilds before describing builds as reproducible.
3. Use a separate deployment identity per environment, short-lived credentials, restricted GitHub environments and production approval. Promote the tested digest. No mutable latest tag. Restrict infrastructure write access to the deployment process. Make emergency access time-limited and independently audited.
4. Record a public start event before rollout. If publication fails, block normal promotion. Append outcomes, including failed, cancelled, partial and rolled-back attempts. Emergency recovery may proceed with an independently retained signed event queued for public reconciliation. Mark gaps visibly and reconcile within 15 minutes of restored publishing.
5. Compare actual service inventory against signed manifests every five minutes through independent read-only infrastructure access. Flag unknown digests, unexpected config, missing events and mixed versions. Record detected manual changes. Display stale or unknown if observation is older than ten minutes. A rollback is a new event linked to its original deployment.
6. Publish a lightweight static transparency page with [GitHub deployment history](https://docs.github.com/en/actions/how-tos/deploy/configure-and-manage-deployments/view-deployment-history) and downloadable signed JSON records. Mirror signed checkpoints outside the deployment account so silent changes can be detected. Start with public CI and static hosting. No dedicated commercial observability service required for alpha.

### Public dashboard contract

Show current observed version per component and environment, rollout percentage, last check, status, source diff, verification instructions and incident links. Separate the intended release from observed state. Provide a chronological history with filters and permanent event links. Retain sanitized release metadata for the life of the project. Never put real customer data in examples.

| Publish from an explicit allowlist | Keep private |
| --- | --- |
| Event ID, timestamp UTC, component, environment label, action, outcome, previous and target digests | Hostnames of private nodes, IPs, network topology, cloud account identifiers |
| Full commit, release tag, workflow link, provenance, SBOM, public policy version, safe configuration manifest | Credentials, raw configuration, environment dumps, secrets or hashes of low-entropy secrets |
| Aggregated rollout progress, sanitized reason code and rollback link | Requests, prompts, user IDs, tenant names, archives, memory contents, raw production logs and infrastructure state |

Public workflow output must be safe at creation. Do not pipe private deploy logs into public CI. Validate the event schema strictly and reject unexpected fields. A public version endpoint reports a release claim. A signed build proves origin within the build trust model. Neither proves what processed an individual request.

### Release acceptance

- From a logged-out browser, follow a production deployment to its exact source, build provenance and artifact digest. Independently verify the artifact using documented commands.
- Simulate a failed staging rollout, cancelled preview, partial canary and emergency rollback. All must appear in the timeline. The live version must remain accurate.
- Introduce a synthetic out-of-band change in a test environment. Observe a public mismatch within five minutes. Stop the observer and verify stale state within ten minutes.
- Attempt to deploy an unsigned or substituted artifact. Reject before rollout and publish a sanitized failure. Test fixtures containing fake secrets must never appear in public logs or events.
- Run a self-hosted instance with outbound access denied. Local recall must work and generate no vendor telemetry.

## 11. Managed confidentiality gate

Public code and deployment records alone cannot prevent a privileged operator from inspecting ordinary server memory. Encrypted backup storage also cannot answer plaintext queries while all user devices are asleep. Treat the managed service as a separate research and cost milestone.

Evaluate confidential execution using [remote attestation](https://docs.aws.amazon.com/enclaves/latest/user/set-up-attestation.html). Bind approved public artifacts to measured software, the secure channel and key-release policy. Protect authorization, search, inference and TLS termination inside the verified boundary. No operator-controlled fallback or unilateral release approval that silently broadens key access. Document hardware trust, update authority, recovery and metadata leakage.

Test that modified workloads, stale evidence, debug mode and unexpected recipients cannot obtain vault keys. Verify how an ordinary third-party MCP client can reach the verified endpoint without trusting a plaintext proxy. If this cannot be demonstrated, label the managed route experimental and retain the owner-hosted alternative. Cloud assistants can read all returned text regardless of hosting.


## Implementation trace • 2026-12-31

The [M1 evidence matrix](STATUS.md) maps R1–R9 to specific demonstration cases. [Measured local latency](BENCHMARK.md) covers the mixed synthetic workload in §7. The M4-06 [synthetic retrieval evaluation](BENCHMARK.md) covers literal and related-word recall. Consistent reference-host latency, the pilot, release requirements and provider paths remain open.

The [M2 matrix](PLAN.md#m2--local-acceptance-matrix) traces local R1–R9 and installation evidence. The measured client is the Go SDK. External providers, deployment transparency enforcement and managed confidentiality remain separate gates.

The [M3 matrix](PLAN.md#m3--owner-hosted-beta-acceptance-matrix) separates offline OAuth and [signed timeline exercises](LEDGER.md) from live owner-hosted and official deployment gates. M3-06 remains open.

The [M4 matrix](PLAN.md#m4--extended-pilot-acceptance-matrix) starts with local per-connection capture. M4-01 covers owner consent and pause for structured MCP submissions. Provider-side collection, per-chat exclusions and historical ingestion remain outside that case.

M4-03 adds [owner-initiated Notes v1 rescans](NOTES.md#rescan-the-same-source). Its checkpoint tracks committed local writes. Provider-side synchronization and source completeness remain unverified.
