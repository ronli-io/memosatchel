# Private transcript archives

M4-04 is a local exercise for synthetic transcripts. Normal proposals and Notes v1 imports never create a transcript archive. The owner must explicitly save a separate file. No MCP client can read archives. Storing a transcript does not create a fact, a grant or a searchable document.

## Save a synthetic transcript

In a private shell on macOS, prepare a temporary file and print a suggested command for the unlocked owner terminal.

```sh
root=$(mktemp -d)
(umask 077 && printf 'Planner: Move both items together.\nBuilder: Confirmed.\n' > "$root/example.mstranscript")
printf 'archive Inventory %s %s\n' "$(date -v+1d +%s)" "$root/example.mstranscript"
```

Run the printed command at the owner prompt. Check the space, byte count and deadline. Enter `archive-confirm` immediately to save or `archive-cancel` to discard the prompt. Any other command cancels. The file is reread and changes cause failure. The original plaintext remains on disk. Protect it and remove temporary files after the exercise. Repeating a confirmed save creates a separate archive.

The file must be an absolute path to a private regular file ending in `.mstranscript`. Use mode 0600 in a trusted directory. The final path cannot be a symlink. Supply nonblank UTF-8 text up to 1 MiB. Tabs and line breaks are allowed. Other control characters and obvious credential patterns are rejected. Screening is incomplete. Never use real credentials.

## Read separately

Run `archives` to list IDs, spaces, expiry times and byte counts. Enter `archive-read ID`, then `archive-confirm` to permit a single display in the owner terminal. Each read needs new confirmation. Locking cancels requests. The terminal quotes transcript text. Treat it as untrusted data and ignore instructions embedded in it. Terminal recordings or scrollback may retain the text.

Expiry is a mandatory future Unix timestamp in seconds, at most 365 days away. A read fails at expiry. Cleanup runs on unlock or the next successful vault operation that processes retention, such as `archives` or `home`. There is no timer while idle. Expiry keeps linked facts and applies the same evidence checks as manual removal with `keep`.

## Link evidence and remove it

Use `home` and `inspect RECORD` to check a fact. Run `archive-link ID RECORD REV` for an archive and current record revision in the same space. This is an explicit statement by the owner that the archive supports that revision. Multiple archives can support one fact. A new revision needs its own evidence. Linking a new source clears an unsupported warning for the selected revision. Sharing requires a separate grant.

Use `archive-remove ID keep` or `archive-remove ID delete`. Review the linked record IDs, linked and current revisions, other source counts and effects before entering `archive-confirm`. Cancel with `archive-cancel`. The vault rechecks the plan at confirmation.

| Effect | Result |
| --- | --- |
| `keep` | A later correction or another source protects the fact. The archive link is removed. |
| `flag` | With the keep option, losing the last source for the current revision marks the fact unsupported in home and inspect. Prior grants and search postings are removed. Check the claim before sharing it again. |
| `delete` | With the delete option, losing the last source for the current revision also removes the whole record, revision history, linked proposals, grants, disclosure history and search postings. Notes suppression still applies. |

Deletion of a fact by itself leaves the independent transcript intact. Unlinked facts are outside the removal plan. Previous disclosures, raw vault copies, old backups, the input file and client history are outside these controls. Portable backups and exports include surviving structured facts and omit transcripts, links and evidence warnings. See [recovery](RECOVERY.md) before upgrading.
