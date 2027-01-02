# Local recovery and migration

Use synthetic records. Try restoring before relying on a backup. Keep all files outside Git and synced folders. Use short absolute paths without spaces in owner commands. The examples use placeholder paths.

## Back up an unlocked vault

Choose two different existing private directories. Use separate storage for the recovery identity. In the owner terminal run

```text
backup /private/path/inventory.age /separate/path/inventory.agekey
```

Each run creates a fresh age identity. Both files are mode 0600 and must be new. Keep the matching pair identifiable. The recovery identity is independent of the operating system key store. Losing it prevents recovery. Anyone with both files can decrypt the backup. Check that the command succeeds before discarding any older backup.

**Older snapshots can bring back deleted content.** On the destination Mac or [experimental Linux account](LINUX.md) use a fresh directory and trusted backup. Review the contents again before sharing. From a shell run

```sh
bin/memosatchel restore "$HOME/.ms-restored" /private/path/inventory.age /separate/path/inventory.agekey --accept-history
bin/memosatchel owner "$HOME/.ms-restored"
```

Type `unlock`, then `home`. Inspect records by their new IDs. Expect no connections. Create new scoped credentials and issue new grants only after review. Neither old credentials nor a previous sharing decision can authorize a disclosure. A failed initialization can leave an unusable new directory. Retry with another fresh directory after checking the files and key store. Never overwrite the source.

For a synthetic [Linux CLI rehearsal](LINUX.md#encrypted-cli-recovery), use the disconnected harness. It exercises the documented restore command and verifies that reusing a reader name does not restore access. The [fresh keyring test](LINUX.md#recovery-with-a-fresh-keyring) uses separate memory-backed filesystems on one host. Keep your recovery identity on independently protected storage.

## Storage full during backup

If the owner terminal reports a backup storage limit, the command received a filesystem error for insufficient space or an exceeded quota. The message omits paths and cannot identify the affected volume. The command does not retry automatically.

1. Keep the source vault and all previously verified backup pairs intact. Treat any files left by this attempt as incomplete and keep any identity file private. The two files finish separately. A late failure while syncing or closing the archive can leave the identity behind.
2. Check available space and quotas for the vault, archive and recovery identity locations. Free space outside the vault or choose other protected storage. Never remove database journals or overwrite earlier backups.
3. Repeat `backup` with two new absolute paths in different private directories. Confirm the success message. Verify the new pair by restoring to a fresh test destination before relying on it.

This hint applies only to the encrypted backup command when the operating system reports a recognized capacity error. Permissions, existing files and other failures can still produce a general denial. The [Linux capacity rehearsal](LINUX.md#backup-capacity-checks) exercises write failures on disposable temporary filesystems.

## Backup could not be finalized

A write can succeed and the operating system can still report a failure when MemoSatchel syncs or closes an output. A changed or missing output path can also trigger this warning. A full disk or quota error takes priority and shows the [storage limit message](#storage-full-during-backup).

Keep previous verified pairs intact. Treat the entire failed attempt as unusable. The recovery identity finishes first and can remain on disk if the archive fails later. Keep that file private. Check storage health, confirm that no other program is moving the outputs and retry with **two new paths**. Restore the new pair into a fresh destination before relying on it.

Use trusted private directories throughout the transfer. Before accepting an output or removing it after failure, MemoSatchel checks that its path still refers to the file it created. It checks the recovery identity again after the archive closes. It leaves an observed replacement alone. This check and removal are separate operations. A concurrent change can still race with cleanup. Protect any leftover files, including failed plaintext exports.

The owner tests inject sync and close errors for each output, verify the failure messages and check a successful encrypted retry. They do not simulate a power cut or guarantee that a device has physically persisted the files.

## Explicit plaintext transfer

**Warning. JSON includes all private wording and earlier revisions in plaintext.** Anyone who can read this file can read the history. In the owner terminal run `export` for a warning, then explicitly acknowledge the risk.

```text
export PLAINTEXT /private/path/transfer.memosatchel.json
```

From a shell use the separate import command. Treat the file and any source labels it contains as untrusted.

```sh
bin/memosatchel import "$HOME/.ms-imported" /private/path/transfer.memosatchel.json --accept-history
```

Both transfers use snapshot schema version 1. The 64 MiB limit applies to decoded JSON. Each record has a space, kind, optional private key, expiry and ordered revisions with text, source and date. Runtime IDs are never exported. Grants, pending proposals, activity, previous share wording, indexes, credentials and capture rules stay behind. New vaults receive a new OS key store item and new opaque record IDs.

## Storage full during unlock

If the owner terminal says the vault remains locked and asks you to check free space, SQLite reported a capacity limit while opening an existing vault for use. This can happen during a schema upgrade. MemoSatchel closes the handle and leaves the vault locked. It does not retry automatically.

1. Quit the owner process. Leave the entire vault directory intact, including any journal or other sidecar file. Keep the protected pre-upgrade copy, old build and key store access.
2. Check free space and applicable storage limits on the vault volume. Free space outside the vault. Allow room for database growth and the rollback journal. See the [sampled sizes](BENCHMARK.md#schema-8-upgrade-rehearsal).
3. Start the same new build and enter `unlock` again. After success, check `home` and preview the intended reader’s wording with `view ID QUERY` before sharing anything. If the failure repeats, stop and preserve the files for private troubleshooting. Never force a schema version, delete a journal or initialize over the existing vault.

The specific hint applies to a typed SQLite capacity error after opening the keyed database. Other failures, including an inaccessible directory, can produce the general denial message. [The controlled rehearsal](BENCHMARK.md#capacity-failure-and-retry) does not cover every filesystem failure.

## Upgrading M1

Quit the owner process before upgrading. Retain the old binary, its OS key store item and a protected copy of the closed directory if rollback matters. A full directory copy contains bearer files. Never transfer it as a portable backup.

Before unlocking an older vault, stop the owner process and preserve a protected copy of the entire closed vault directory and access to its original OS key store item. Older builds reject schema 8. To roll back, use the original copy with its matching build. Changes made after the upgrade are absent from that copy.

Schema 8 gives each grant an internal integer key and rebuilds the recipient search tables from the authoritative grants. Allow free space for a second grant table, index rebuilds and the rollback journal. Unlock may take longer on a large vault. On failure the transaction rolls back and the vault stays locked. Preserve the original copy, resolve any storage problem and retry with the new build. Never edit the schema version manually. Portable backups still omit permissions and search indexes. See [ADR 0012](adr/0012-grant-postings.md).

In the [synthetic rehearsal](BENCHMARK.md#schema-8-upgrade-rehearsal), 100,000 short grants used 22.39 MiB above the starting database size at the sampled peak. With longer wording, 10,000 grants used 41.33 MiB extra. The rollback journal accounts for much of this temporary space. Allow additional headroom and separate space for your protected copy. Record count alone cannot predict the requirement. Never run the synthetic fixture builder on an existing vault.

Schema 7 keeps existing evidence warnings per revision and starts with no file decisions. Portable snapshots preserve surviving revision text but omit decision fingerprints and warnings. After restore, check the source before reimporting.

Schema 6 adds [private transcript archives](ARCHIVES.md). An upgrade starts with no transcripts or links. Both portable formats omit transcripts, evidence links and unsupported warnings. Surviving facts and their revisions remain. Inspect them before re-sharing after restore. Archive expiry does not remove old backup files, original plaintext inputs or raw database copies. Manage the lifetime of those copies separately.

Schema 5 adds vault-local [rescan checkpoints](NOTES.md#rescan-the-same-source). Schema 4 rows retain duplicate detection and suppression. Missing-item counts begin when a row is first added or updated under schema 5. Portable recovery excludes these checkpoints.

Schema 4 adds source references for [historical notes](NOTES.md). Upgrading from 3 preserves existing consent. Use the current build to restore snapshots with historical records. The source reference table and deletion suppression markers stay out of snapshots. Replaying files after recovery can duplicate records.

Unlock upgrades schema 2 to 3 transactionally before applying schema 4. Each connection starts unpaused with automatic preference capture off. Reconfirm any desired local rules after reviewing [the capture controls](OWNER.md#capture-controls). Pauses and capture settings survive restart and stay out of portable backups, which contain no connections.

For schema 1, the same transaction first upgrades to 2 and rebuilds recipient indexes. Existing grants and scopes remain in effect. Unavailable metadata defaults to fact and legacy. Old approved proposal duplicates are removed because M1 did not link them to records. Pending proposals remain. Rollback requires the original copy. Do not run the old build against upgraded data.

Export and backup validate every revision against the import rules. Legacy credential-like material can block both operations even after a correction. Inspect history privately. If you choose to remove that history, create a new sanitized record first, verify it, then explicitly delete the old record and retry. Deletion is irreversible. Keep the protected original until migration is verified.

## Interrupted owner or upgrade

1. Confirm the old owner process has exited. Keep the vault directory intact, including any `vault.db-journal`. Never delete the journal or copy the database alone during recovery.
2. Restart the owner from the same private local directory. On macOS and Linux it automatically reclaims an unchanged, same-user 0600 `vault.sock` only when the connection is refused and it holds the directory lock. Live listeners, unexpected files and ambiguous errors block startup.
3. If startup still fails, check directory ownership and mode 0700. A crash between bind and permission setup can leave a different socket mode. Only after ruling out any running owner and confirming the path is your stale Unix socket may you remove that socket alone. Leave unknown files and symlinks untouched.
4. Unlock explicitly. SQLCipher can roll back an unfinished transaction and retry the upgrade. A committed upgrade should reopen at the new version. Check grants before resuming client activity. If unlock keeps failing, preserve the entire directory and use the verified backup procedure.

### Linux capacity rehearsal

The [isolated checks](OFFLINE.md#isolated-linux-checks) reproduce an actual kernel capacity error on a disposable memory-backed filesystem, separately from SQLite page limits. After clearing only the synthetic filler, the tests inspect legacy grants before allowing upgrade and retry. This does not exercise device failure, torn writes or power loss. Do not create filler files on an owner machine.
