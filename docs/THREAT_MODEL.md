# Initial threat model

| Boundary | Risk | Control to test |
| --- | --- | --- |
| Model to vault | Fabricated identity, injected commands | Bind identity outside arguments. No owner tools. Treat returned content as inert data. |
| Index to recipient | Private wording or cross-project leaks | Index approved variants only. Recheck grant and revision before sending. [Validate every ranked posting](adr/0014-ranked-posting-checks.md), including the truncation lookahead. Discard a mismatched page before retrying. |
| Storage to disk | Unlocked journal, debug log, recovery material | Check storage mode, key separation, lock behavior and synthetic markers. |
| Owner transfer to storage | Another process replaces an output before error cleanup | Check the created file against the path without following a replacement symlink. Use trusted private directories because checking and removing are separate operations. See [recovery limits](RECOVERY.md#backup-could-not-be-finalized). |
| Linux owner to Secret Service | A different provider, locked collection, duplicate item or competing creator supplies the wrong key | Trust the login session, require the unlocked login collection, use non-replacing creation and reject ambiguous lookups. See [ADR 0015](adr/0015-linux-keyring.md). |
| Owner restart | A second listener displaces a live owner or removes a replacement file | Lock the private directory on macOS and Linux, probe without credentials and check socket identity. [Same-user limits](adr/0013-owner-restart.md) apply. |
| Owner to cloud client | Recipient keeps a result | Preview exact text. Warn that revocation affects future calls only. |
| Contributor to release | Untrusted code receives deployment access | Separate read-only verification from protected promotion. |
| Imported conversation to inference | Secrets, stale data or malicious instructions | Opt in per source, screen locally and isolate proposed changes from grants. |

An unrestricted agent running as the owner, a compromised unlocked machine and a malicious binary can exceed these controls. Require isolation for untrusted tools. Review this model when adding a new trust boundary.

## Device connection

[Device access](adr/0017-device-stdio.md) depends on host authentication and independently verified public keys. Secret paths, pairing metadata and account names may appear in local configuration and process listings. The bearer stays on the host. A device identity grants use of the selected connection. An assistant with unrestricted device file access can read other keys. Do not share an SSH account with untrusted programs. Lock or revoke on the host to deny new calls. A client may retain previously delivered results. Closing the remote window does not recall an in-flight submission.

## Native owner window

The [Mac window](adr/0016-native-owner.md) is a trusted owner channel alongside the terminal. It holds one page of private memories and may display proposals. No owner data is exposed to the static homepage. AppKit, SwiftUI, accessibility services, screen recording, OS text features, window previews and same-user software remain part of the desktop trust boundary. Lock explicitly before leaving. Notification and idle handling cannot guarantee immediate lock on every system event. Practice has a disposable key and no listener. Saved sessions use existing scoped local sockets and owner credentials. No change to model tools.

## Pilot preparation

The [study materials](PILOT.md) and answer key are public synthetic fixtures. They must remain separate from participant records. Repository access, web search or shared model context can expose the answer without a handoff. Disable those paths in both conditions. A small cohort can be identifiable even after removing names. Keep coded counts and optional themes outside Git, separate contact details, honor withdrawal before aggregation and suppress rare breakdowns. A non-identifying incident hold survives withdrawal. No runtime collection is part of the rehearsal.

## M1 limitations

The OS account and foreground terminal authenticate the owner. The Keychain service is com.memosatchel.vault.v1. Bearer files in the 0700 directory are plaintext and usable by any software with the same access. Separate clients exercise credential scopes, without sandboxing the host apps. Owner review displays quoted untrusted proposal text on the terminal. Terminal history, clipboard sync, crash dumps, swap, native libraries and memory remnants are outside the marker tests. Closing handles does not guarantee erasure of Go strings or native buffers.

Access is serialized at the vault transaction. A response authorized before a lock or revoke can still arrive afterwards. A new call must pass live checks. Grant wording is authoritative. FTS rows must agree with the live grant, space and revision before selection. Encrypted activity metadata includes identifiers. The M2 controls below supersede M1 retention and deletion behavior.

## M2 changes

New vaults and restores start without connections. A scoped credential can still be copied by software with access to the same account. Validate names and file permissions, confirm credential identity during discovery and check live authority on each request. A writer can target an edit only while it has a current visible grant. Recheck this at approval. Input screening rejects some common credentials but cannot classify every secret. The opt-in preference rule accepts only named literal choices and creates no grants.

Recovery identities and explicitly requested JSON exports are plaintext secrets. Restrict their storage, keep the recovery identity separate and use trusted media. The encrypted file is authenticated during recovery. Possession of a recipient public key does not establish authorship. Imported records get new IDs, no permissions and no automatic capture rules. Review every item before sharing. See [recovery](RECOVERY.md).

Deletion removes linked records, revisions, proposals, disclosure history, grants and index entries. SQLite and FTS secure deletion are enabled. Activity retains content-free metadata for 30 days, pruned on successful transactions. Neither physical storage erasure nor removal from previously copied snapshots, OS logs, terminal scrollback, clips or model histories is guaranteed. Prior M1 limitations around local account trust still apply.

## M3 offline resource boundary

The trusted setup supplies one unlocked vault, connection name, OAuth policy and pinned issuer key. The issuer can mint access to this connection within its configured ceiling. The resource checks a signed access token on each request. A stolen bearer is replayable until expiry or local revocation. No online revocation lookup or proof of possession is implemented. The public discovery response exposes the configured issuer, resource and available scopes.

The vault checks expiration after acquiring its lock even if the SDK detached the call from request cancellation. A targeted edit needs both scopes and a current record grant. New OAuth proposals always require review. Only local submissions can use automatic preference capture. The owner-only scope preview is a snapshot and never creates consent. Use a dedicated connection per provider because grants, retry keys, activity, rate limits and revocation are shared by connection. Do not log headers, request bodies, query strings, grants or parser diagnostics. A future host needs timeouts, admission limits, key rotation, issuer compromise handling, clock monitoring and owner-controlled TLS. No reverse proxy or forwarded identity is trusted.

The [signed rehearsal](LEDGER.md) assumes a trusted local directory and a fixed fixture definition. Keep generated files separate from vaults. A substituted bundle and key, compromised signer, concurrent filesystem mutation and false infrastructure observations require independent controls.

## M4 local capture

The owner terminal controls capture. Each pause applies to one connection across its sessions. The vault serializes the change with submissions and approvals. A write completed before the pause remains stored. Paused attempts fail before persistence. Pending items can still be rejected. The pause has no effect on previously granted reads. Disconnect separately to stop those. A provider can queue new attempts after resume. No per-chat identity or provider-side controls are assumed. Capture state and changes appear as connection metadata. Review [ADR 0006](adr/0006-capture-pause.md) before changing this boundary.

## M4 historical notes

Treat file contents, timestamps and source revisions as untrusted. The owner chooses a stable, nonsensitive source label and destination space. Only the owner terminal opens local note files. Keep the file and its directory under owner control. The preview exposes counts, dates and destination metadata. It omits row text and IDs. Temporary input bytes are cleared where possible. Go strings and operating system caches can retain copies. Filesystem checks assume trusted local processes. The plaintext original is never removed automatically. Only encrypted private records and minimal references persist in the vault. See [ADR 0007](adr/0007-historical-notes.md) for replay and recovery limits.

## M4 rescan controls

The owner chooses the same space and source label for each rescan. A file can claim any ID or source revision. Check it before confirming because eligible revisions withdraw grants. Missing rows cannot erase records. Checkpoints contain aggregate counts and an encrypted source reference that allows correlation inside the vault. Predictable identifiers can be guessed by someone with database access. Never publish these references. Clearing a suppression marker requires a separate owner confirmation and allows a later reimport. Previously returned copies remain outside the vault.

## M4 archives

Owner entry, storage confirmation and single-use read confirmation share the trusted terminal. Same-user software, terminal scrollback and recording remain risks. There is no independent second factor. A transcript stays in a separate SQLCipher table with no MCP or fact-search route. The source file is outside vault control. Only use private directories. The credential screen is incomplete. Expiry depends on the local clock. Cleanup commits on a subsequent successful retention transaction. A denied request can roll back cleanup. Neither erasure on flash media nor removal of prior copies is guaranteed. See [ADR 0009](adr/0009-private-archives.md).

## Conflict evidence

Only the trusted owner terminal displays competing text and undo previews. Quoting prevents terminal controls from running but leaves private text in scrollback. Never follow instructions in the text. The vault rechecks sender authority for targeted approvals, binds file decisions to the preview and invalidates grants on replacement. Rejected file variants leave encrypted fingerprints vulnerable to guessing if extracted. Existing proposal retention still applies to rejected assistant edits. No conflict command is registered with MCP.

## Related words in recall

A short English question can match approved wording through a [fixed local vocabulary](adr/0011-local-recall.md). A related word may be ambiguous. Treat returned text as untrusted and check the source before acting. Do not rely on obscure phrasing for privacy. Share only wording and labels that the recipient may retrieve in full.

The vault expands literal misses inside the original authorized transaction. Both searches use the same recipient index, current grant and revision, space, approved body and labels. They exclude stale postings and expired records. No client chooses the vocabulary. A revoked client cannot reuse a previous brief through recall or copy. Previously delivered text remains outside vault control.

## Grant lookup identity

Schema 8 assigns a fresh internal integer to each grant and uses it as the reader index row ID. These integers can reveal insertion order. Keep them inside the encrypted vault. They carry no authority. A stale row or a row pointing to another recipient must fail the [serving join](../internal/app/search.go) even if its words and record ID match. Replacement, expiry and revocation still apply on every request. No previous answers are reused.

## Capacity failures

The existing-vault unlock transaction runs under the vault mutex. If SQLite reports a full database, close the keyed handle and clear the vault connection before returning the owner-only [recovery hint](RECOVERY.md#storage-full-during-unlock). Never include file paths, SQL errors or partial results in model responses. Neither recall nor proposal submission retries failed storage operations automatically. A local connection page limit tests rollback without filling a shared disk.
