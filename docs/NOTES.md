# Import historical notes

M4-02 accepts one synthetic structured format. Use a private local terminal, a temporary vault and synthetic notes. Each import or rescan runs once in an existing space. It creates no grants or background connection. It cannot read a provider account or capture transcripts. For whole-vault recovery use [recovery](RECOVERY.md).

## Try the fixture

From a shell, create a private plaintext file and print its path.

```sh
root=$(mktemp -d)
(
  umask 077
  printf 'MemoSatchel-notes-v1\n' > "$root/example.msnotes"
  printf 'dispatch-1\t1\t2026-01-01T10:00:00Z\tdecision\tUpdate both locations together.\n' >> "$root/example.msnotes"
  printf 'dispatch-2\t1\t2026-01-02T10:00:00Z\tfact\tA transfer has two endpoints.\n' >> "$root/example.msnotes"
)
printf '%s\n' "$root/example.msnotes"
```

In the unlocked owner terminal, replace the path below with that absolute path. Keep the same source label for later copies from this notebook.

```text
ingest Inventory Notebook /absolute/path/example.msnotes
ingest-cancel
ingest Inventory Notebook /absolute/path/example.msnotes
ingest-confirm
home
```

Review the destination, date range of valid rows, counts, rough local time and archive setting before confirming. The first preview in an empty space shows two new items. Only the immediately following `ingest-confirm` can commit. Every other command cancels the pending import. A changed file, changed row decisions or a different unlock requires another preview. A failed write rolls back the batch. A successful import adds private records with fresh vault IDs. Use `inspect RECORD` to check the source and date before manually sharing anything. Treat imported claims as untrusted.

Repeat the preview. Expect two duplicates and no confirmation prompt. A rejected or conflicting row never updates an existing fact. New rows in the same file remain eligible. No archive is created. **The original plaintext file remains on disk.** Keep it out of source control, sync folders and logs. Remove temporary files when finished.

## File contract

- Use a regular owner-private file ending in `.msnotes` with no group or other permissions. A final symlink is rejected. Maximum 1 MiB, UTF-8, literal tabs, LF or CRLF. No quoting, escapes or multiline text.
- The first line is exactly `MemoSatchel-notes-v1`. Follow with 1–500 rows, each with five fields in order. Unsupported headers, invalid UTF-8, out-of-range counts or duplicate valid IDs within a file reject the batch.
- Each row has a stable ID (1–64 ASCII letters, digits, underscores or hyphens), source revision (1–2147483647, no leading zeros), UTC timestamp in whole seconds like `2026-01-01T10:00:00Z`, kind (`fact`, `preference`, `decision` or `handoff`) and nonblank text of at most 2,000 characters. Control characters and detected credential patterns are rejected. Screening is incomplete. Never use real secrets.
- Choose an existing space and a stable source label following the [owner naming rules](OWNER.md). The destination and source label come from the owner. The file cannot set permissions or choose vault record IDs. Dates and kinds are unverified claims.

## Rescan the same source

After the example above, edit the file outside MemoSatchel. Keep both IDs. Change the second field of `dispatch-1` from `1` to `2` and update its wording. Run the same preview again. Expect one update and one duplicate. Read the input privately before confirming. The preview shows aggregate counts only.

```text
ingest Inventory Notebook /absolute/path/example.msnotes
ingest-confirm
sync-status Inventory Notebook
```

**Updating a note clears every previous sharing grant and search entry for that record.** Check the result in `home` and `inspect RECORD`. Share again only after reviewing the new wording. Earlier revisions stay in private history. Another exact rescan should have no eligible writes.

Identity uses the vault, space, source label and item ID. Case matters. A different label or destination creates independent records. A new ID can start at any valid revision. For an existing ID the source revision determines ordering, regardless of the supplied timestamp.

| Preview count | Meaning |
| --- | --- |
| `updates` | Immediate successor with the same kind and no intervening local edit. Even unchanged wording at a new revision withdraws prior grants. |
| `duplicates` | Exact repeat of the last imported version, including after local correction. |
| `conflicts` | Changed payload at the same revision, changed kind at a newer revision, or local edits that a newer row would overwrite. |
| `stale` | Older than the last imported source revision. |
| `gaps` | A newer revision skips one or more versions. Supply the intervening versions in order, one file per step. |
| `suppressed` | The owner deleted this source item. It stays deleted. |
| `missing` | Previously tracked live items absent from the valid rows. A malformed row may also count as rejected. This count is separate from the row total. Omission never deletes anything. |

Only confirmed new rows and updates change records. Skipped rows do not hold back eligible items. The checkpoint advances once per committed batch, even for a partial import. It records the last successful write time, counts and local generation. The skipped count excludes duplicates and missing items. A cancelled, failed or duplicate-only scan leaves it unchanged. A checkpoint does not establish that a source is complete. There is no background connection.

Schema 4 imports retain their IDs and revision history. The missing count only covers items added or updated after upgrading to schema 5. Earlier rows have no stored source grouping.

## Allow a deleted note to return

Deletion keeps a minimal marker without the original text. Only if you intend to allow reimport, enter `forget-suppression Inventory Notebook dispatch-1` using the **source item ID**. Type `forget-confirm` as the very next command. This clears only a deleted item's marker. It cannot remove a live mapping. No record returns until another confirmed import.

Portable snapshots preserve the records with source `historical` and their dates. They omit the import ledger, including checkpoints and suppression markers. Reimport into a recovered vault can therefore duplicate or restore previously deleted material. Check the [upgrade and recovery precautions](RECOVERY.md). See [measurements](BENCHMARK.md) for the estimate assumptions.

## Review conflicting notes

In the unlocked owner terminal use the same source and file as the preview.

```text
review-notes Inventory Notebook /absolute/example.msnotes
decide-note 1 edit Owner replacement text
```

Read the current and incoming evidence before choosing. The index starts at 1. Use `decide-note 1 accept` to take same-kind text or `decide-note 1 reject` to keep the current record and grants. Editing keeps the record kind. Accept and edit create private owner revisions and clear grants. The source checkpoint stays unchanged, so later source updates still need review after a correction.

Decide immediately. Any other command cancels. A changed file or conflicting revision invalidates the preview. Repeat review for each choice, up to 20 visible rows at a time. The ingest count `resolved` tracks previously decided conflicts matching the same parsed variant. Record deletion clears decisions and retains the usual source suppression. Undo leaves decisions intact.
