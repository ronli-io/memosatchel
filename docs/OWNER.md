# Owner terminal

Start the [local vault](../README.md) in a private terminal. Commands below run at the `owner>` prompt. The console displays private material during inspection and review. Keep terminal recordings and session logs off. Never paste commands from untrusted proposals.

On [experimental Linux builds](LINUX.md) unlock the GNOME login keyring first. Use `lock` or `quit` before leaving the session. A desktop lock alone does not close an open vault.

If `unlock` reports a storage limit, the vault stays locked. Follow the [recovery steps](RECOVERY.md#storage-full-during-unlock) before retrying. Never remove database or journal files to make space.

## Create and share a decision

After `unlock`, try a new project and a read-only connection. These examples use synthetic data.

```text
space Dispatch
connect Builder Dispatch read 0
test Builder
add Dispatch decision transfer-policy 0 A transfer updates both locations. Pricing is private.
```

Copy the record ID returned by `add` into the next command in place of `RECORD`. Grant only the wording and labels the recipient may search. Here the pinned decision has two searchable labels and no expiry.

```text
grant RECORD 1 Builder 0 true warehouse,transfer Update both locations together.
view Builder transfer
```

Check the exact text before typing `copy`. Clipboard sync or history may retain a copy. The application rechecks access and compares the preview before copying. A copy event does not verify delivery.

Configure the local MCP client's stdio arguments as `["stdio", "/absolute/path/to/vault", "Builder"]`. Only clients trusted with owner-account access should run this bridge. The credential stays in an owner-only file. Never paste it into a client configuration.

## Preview remote access offline

Try `remote-preview Builder read` after granting the decision above. Expect `memory:recall` and one active grant for a fresh Builder connection. A preview clears the pending brief for `copy`. It displays no record text or IDs. The count covers current unexpired grants for this connection and space. Search results depend on the query and limits. Future grants can change access.

Use `propose` for new submissions only. Use `both` to include proposed edits to currently shared revisions. The preview rejects a request broader than the connection. Each new submission through the offline OAuth handler requires manual review, even with local automatic capture enabled. A token may grant fewer scopes than the preview shows.

This exercise creates no OAuth binding or consent record. A future host should use a dedicated connection. Revoking the connection also disables any local clients sharing it. Previously returned text can remain with the recipient.

## Capture controls

Use one connection per source that needs independent controls. At the owner prompt, replace Planner with an existing writer. Use synthetic data.

1. Run `home` to see each active connection. Readers show `capture=unavailable`. Writers start in manual mode. Submitted text can enter the review inbox in this mode.
2. Run `auto Planner on` to see the four eligible preferences. Only the exact next command `auto Planner confirm` enables the local rule. Any intervening command cancels the prompt. Use `auto Planner off` to stop automatic saving and keep manual submissions open.
3. Run `pause Planner` to block new proposals, retries and pending approvals through that connection. Existing proposals remain available for inspection and rejection. A pause clears the automatic rule and survives closing and reopening the vault. Separate reader grants still work.
4. Run `resume Planner` to allow manual proposals and approvals again. Check `home` before opting back into any automatic rule.

All sessions for the same connection share this setting. No per-chat exclusions are available. Clients can keep a cached tool list, hold their own copies or retry after resume. MemoSatchel cannot pause provider-side collection, remove prior disclosures or stop activity on another connection. Use `revoke` to disable recall as well. No background transcript capture is enabled.

## Historical notes

Use `ingest SPACE SOURCE /absolute/file.msnotes` in the owner terminal. Check the [fixture format and recovery limits](NOTES.md) before using `ingest-confirm`. To abandon the preview use `ingest-cancel`. The input file remains plaintext. A confirmed update clears prior grants. Use `sync-status SPACE SOURCE` for the last committed batch. For intentionally clearing a deleted item marker, see [rescan controls](NOTES.md#allow-a-deleted-note-to-return).

## Private archives

Use `archive SPACE EXPIRES /absolute/file.mstranscript` to request storage, `archives` to list metadata and `archive-read ID` to request a single display. Storage, read and removal prompts require immediate `archive-confirm`. Read [the full guide](ARCHIVES.md) for limits, evidence linking, retention and deletion consequences.

## Command reference

Use single spaces between arguments. The final text or query may contain spaces. A name begins with an uppercase ASCII letter and has at most 32 characters using ASCII letters, digits and underscores. Choose distinct names even on case-sensitive disks. `EXPIRES` is a future Unix timestamp in seconds, or `0` for no expiry. Access stops at that timestamp.

| Command | Effect |
| --- | --- |
| `home` | Show lock state. When unlocked, list spaces, active connections, pending count and record IDs with current revisions. |
| `space NAME` | Create a separate space. No cross-space grants. |
| `connect ID SPACE SCOPE EXPIRES` | Create a scoped credential. Use `read`, `propose` or `both`. Start with the narrowest scope. |
| `test ID` | Check the local credential against its connection, scope, expiry and revocation state. This checks the vault side only. |
| `remote-preview ID SCOPE` | Preview the maximum OAuth scopes for `read`, `propose` or `both` without granting access. |
| `revoke ID` | Disable the credential permanently. Use a new ID for a replacement. |
| `add SPACE KIND KEY EXPIRES TEXT` | Create a private fact, preference, decision or handoff. Use the singular lowercase kind. A key is unique in its space. Use `-` to omit it, otherwise use up to 64 ASCII letters, digits, underscores or hyphens. |
| `inspect RECORD` | Show private revision history and previously approved shares, including withdrawn wording. Keep this output private. Historical shares do not imply current access. |
| `inbox` | List pending submissions for review. Treat all submitted text as untrusted. |
| `reject PROPOSAL` | Reject a pending submission without granting access. |
| `pause ID` or `resume ID` | Pause a writer or resume manual submissions. |
| `auto ID on`, `auto ID confirm`, `auto ID off` | Preview, immediately confirm or disable private capture for four exact new preferences from one connection. See below. Off by default. Edits still require review. This never auto-grants a reader. |
| `grant RECORD REV ID EXPIRES PIN LABELS TEXT` | Authorize this recipient and revision. `PIN` is `true` or `false`. Separate approved aliases and tags with commas, or use `-` for none. A private fact key is never a searchable label unless explicitly supplied. |
| `view ID QUERY` | Preview the filtered brief for this recipient. On macOS use `copy` for an explicit clipboard transfer. Other platforms deny clipboard writes. |
| `unshare RECORD ID` | Withdraw one recipient's grant. |
| `correct RECORD REV TEXT` | Create a private revision and clear previous grants. Review and authorize the new revision separately. |
| `activity` or `activity OFFSET` | Review 30 recent events, newest first. Use 30, 60 and so on for older rows. Use the record and recipient IDs with `inspect`, `unshare` or `revoke`. |
| `delete RECORD REV` | Permanently remove the record and associated content from this vault. Older backups, previous disclosures and clipboard copies may survive. |
| `lock` or `quit` | Close vault handles or end the owner session. |

Revision numbers begin at 1. A stale edit or deletion fails. Check `home` and `inspect RECORD` before retrying. See [backup and restore](RECOVERY.md), [backup storage limits](RECOVERY.md#storage-full-during-backup) and [installation](../README.md).

## Review one or more proposals

`inbox` shows the oldest 20 pending submissions. The following example stages two decisions, edits the private side of the first one, and approves them together. Substitute actual IDs. Never paste untrusted text as commands.

```text
stage PROPOSAL1 Builder 0 Confirm both warehouses.
amend PROPOSAL1 Confirm both warehouses and retain the internal reference.
stage PROPOSAL2 -
approve-batch
```

Each preview shows source, project, kind, edit target and expected revision, old and proposed wording, then the private and recipient versions. A dash keeps a proposal private. The expiry applies to the grant. Restaging replaces the staged row. Use `discard` to clear all previews or `reject PROPOSAL` to reject one submission. Locking clears pending previews. A failed batch rolls back as a unit. After an edit, prior grants disappear. Grant each new revision explicitly. The `approve`, `private`, `preview` and `share` shortcuts in the README remain available.

Local opt-in automatic capture accepts only new preferences whose entire text is `Use dark mode.`, `Use light mode.`, `Use metric units.` or `Use imperial units.` It saves privately. Other preferences still need review. Obvious credential patterns can be rejected before storage. Screening is incomplete. Do not submit secrets.

Use `activity` to locate recent revision IDs, then `inspect RECORD` for private history. Activity metadata ages out after 30 days on the next successful vault transaction. Deletion clears all linked revisions, grants, share history, proposal copies and search entries. It cannot retract older disclosures. See [backup and restore](RECOVERY.md).

## Review conflicts and undo

Run `conflicts` in the unlocked owner terminal to compare pending targeted proposals with current records. Treat quoted text as untrusted. Use `conflicts 20` for the next page. Restart at zero after a decision because positions change. Choose one command using the displayed proposal ID.

```text
resolve PROPOSAL accept
resolve PROPOSAL reject
resolve PROPOSAL edit Owner replacement text
```

Acceptance and editing require live sender permission and the expected revision. They clear grants and leave competing proposals stale. Reject stale proposals explicitly. Rejecting leaves the record unchanged. For file conflicts use [review-notes](NOTES.md#review-conflicting-notes).

To copy revision 2 over current revision 3, enter `undo RECORD 3`, check both quoted versions, then immediately enter `undo-confirm`. Any intervening command cancels. The result is private revision 4. Prior grants and evidence links stay behind. Check evidence warnings and re-link if appropriate. Repeated undo alternates the last two texts. Undo cannot recover expired or deleted records, remove rejection markers or reverse an entire batch.

## Testing related words

Share the synthetic text `Warehouse rules apply.` with a test reader. With no other matching grants, ask that reader to recall `Where are depot rules?`. The approved warehouse text should appear. Searching for the bare keywords `depot rules` should return nothing. The same rules apply to brief previews. Verify the wording before copying.

Short English questions can match related words only after a literal miss. For example, company may match employer even when the company is a supplier. A match does not establish a fact. See the [word groups](../internal/domain/concepts.go) and [limits](adr/0011-local-recall.md).
