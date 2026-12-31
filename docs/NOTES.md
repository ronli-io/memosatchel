# Import historical notes

M4-02 accepts one synthetic structured format. Use a private local terminal, a temporary vault and synthetic notes. This is a one-time import into an existing space. It creates no grants or background connection. It cannot read a provider account or capture transcripts. For whole-vault recovery use [recovery](RECOVERY.md).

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

## Repeat imports and limits

Identity is scoped to the same vault, space, source label and item ID. Names are case-sensitive. Different source labels or different destination spaces create independent records. An exact repeat of the original row counts as a duplicate even after an owner correction. Changed content, kind, timestamp or revision counts as a conflict. A deleted record leaves a minimal suppression marker to prevent reimport. No content is kept in that marker. Clearing suppression and incremental updates remain future work.

Portable snapshots preserve the records with source `historical` and their dates. They omit the import ledger, including suppression markers. Reimport into a recovered vault can therefore duplicate or restore previously deleted material. Check the [upgrade and recovery precautions](RECOVERY.md). See [measurements](BENCHMARK.md) for the estimate assumptions.
