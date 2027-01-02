# Experimental Linux owner vault

Use only synthetic fixtures in a disposable GNOME account. This path needs independent human review. The default Linux build keeps persistent keys disabled. The macOS workflow is unchanged.

## Isolated verification

From a trusted committed checkout with Git, Docker, Bash and Python 3.10+, run `bash scripts/linux_test.sh`. Follow the [container requirements](OFFLINE.md#isolated-linux-checks). The image installs libsecret development files, GLib tools, D-Bus and GNOME Keyring. The disconnected verification container uses a temporary home, fresh session buses and a disposable login password supplied through stdin. No personal key store, display, daemon socket or host directory is mounted.

The test harness builds a second binary with the `libsecret` tag. It checks native key operations with the race detector, restores an encrypted backup, checks that imported history carries no grants and exercises a locked collection. It then starts a separate bus and daemon with the same disposable home and checks that the saved key reopens SQLCipher. Do not run the keyring script directly or set its internal opt-in variables on a personal desktop.

### Owner and stdio rehearsal

The harness runs the tagged executable through the [two-client walkthrough](../README.md#connect-two-local-mcp-clients). Debian’s util-linux `script` supplies a private pseudo-terminal for the owner. The transcript goes to `/dev/null`. A separate test attempts piped commands without a controlling terminal and requires refusal. The SDK starts each stdio adapter with only a locale setting in its environment. This checks independence from the owner’s session variables. It does not isolate processes running as the same user.

| Keyring stage | Required behavior |
| --- | --- |
| create | Initialize a fresh encrypted vault. Start locked, unlock and create proposal-only A and read-only B. Check tool discovery and the pending inbox. B sees no pending result. After approval, B receives only the approved wording. Searching for pricing returns nothing. Locking denies the next call. |
| locked | Start a new owner while the login collection is locked. Unlock fails and the inbox stays inaccessible. |
| reopen | Start a fresh bus, daemon and owner. Explicitly unlock and verify B’s saved access and the approved wording. Check lock and unlock on the same SDK session, then revoke B and require denial on the next call. |

Each stage requires an explicit pass for both `TestSecretServiceRestart` and `TestNativeHandoff`. The SDK checks both text and structured results and rejects unexpected adapter diagnostics. The CLI fixture disappears with the container’s temporary filesystem. These tests cannot establish desktop login behavior, keyring encryption at rest or compatibility with provider clients.

### Encrypted CLI recovery

The [owner backup and restore](RECOVERY.md#back-up-an-unlocked-vault) rehearsal uses an approved record with private pricing and a narrower grant to B. Before the bus restart, the owner creates two encrypted backups with separate recovery identities. The test checks nonempty regular files with mode 0600 in private directories on distinct 4 MiB temporary filesystems. Before creation, `TestRecoveryMounts` requires empty tmpfs mounts with distinct device numbers, separate from the vault’s temporary storage. A separate `TestFileCommands` process uses umask 022 to detect regressions such as requesting 0666. This checks effective permissions under that mask.

After restart the CLI must refuse missing acknowledgement, a missing identity, a valid identity from the other backup and a truncated copy. The first two cases must leave no destination. Any remaining failed destination must have no adapter credentials and must refuse unlock. The test checks fixed diagnostic text without printing subprocess output.

The intact pair must restore into a fresh locked vault. Owner inspection must show the private wording and original author under a new record ID with no shared revision history. No credential files or active connections may appear. A newly created reader also named B gets no results until the owner grants new wording. The original reader must still receive its original grant. Look for explicit passes for `TestNativeHandoff/restore` and all four refusal cases in the reopen stage.

### Backup capacity checks

Before creating the recovery pair, the harness runs `TestBackupCapacity/archive` and `TestBackupCapacity/identity` separately. Each case requires two empty, distinct 4 MiB tmpfs mounts. It checks the opened filler file’s device and filesystem geometry, writes at most 4 MiB plus a one-byte probe and requires kernel ENOSPC with zero free blocks. Never use host directories for this exercise.

The owner must report the [backup storage hint](RECOVERY.md#storage-full-during-backup) and leave both output directories empty after the tested write failure. The harness closes the unlinked filler, retries with fresh names, restores the pair and checks the synthetic record. Both mounts must be empty again before continuing. Quota handling uses simulated errors. Separate [owner tests](RECOVERY.md#backup-could-not-be-finalized) inject sync and close errors. Physical device faults and sudden power loss remain unverified.

### Recovery with a fresh keyring

After checking the source session, the harness starts two more D-Bus sessions. Look for an explicit `TestIndependentRecovery` pass in each stage.

1. **independent** creates a fresh temporary home and login keyring with a new disposable password. The new session must fail to unlock the source vault. The matching archive and identity must restore a private vault that requires fresh approval for B. The harness then removes access to both recovery directories inside the container.
2. **verify** starts another daemon with the new home and password. It requires a permission error at each recovery file path. The restored vault must start locked, unlock with its own keyring and return only B’s newly approved wording. A private pricing query must still return nothing.

Both homes run as the same non-root Unix user. That user can change directory permissions again. All temporary filesystems share a host and disappear together. This exercise covers recovery without the original keyring and restart without readable backup inputs. It cannot establish account isolation, independent physical storage, power-loss recovery or desktop login behavior.

## Desktop prerequisites

Use an isolated, trusted GNOME session with a password-protected login keyring. Verify the keyring is protected before creating a test vault. An unlocked collection alone cannot establish how it is stored on disk. Require an absolute local Unix session bus path in `DBUS_SESSION_BUS_ADDRESS`, a private `XDG_RUNTIME_DIR`, and an unlocked GNOME login collection. Do not forward a session bus into an untrusted environment. Desktop programs running as your account may be able to retrieve these keys.

Use the Go version pinned in go.mod and a C toolchain with pkg-config, libsecret-1 development files, and SQLCipher 4.22.0 with FTS5. The following assumes the private SQLCipher installation layout in [the Dockerfile](../scripts/linux.Dockerfile), where the library named libsqlite3 in /opt/cipher is SQLCipher. Do not substitute system SQLite. From the repository root run

```sh
export CGO_ENABLED=1 GOFLAGS=-tags=libsqlite3,libsecret
export CGO_CFLAGS=-I/opt/cipher/include
export CGO_LDFLAGS="-L/opt/cipher/lib -Wl,-rpath,/opt/cipher/lib"
pkg-config --modversion libsecret-1
go mod verify
go test -count=1 ./internal/storage
go build -o bin/memosatchel ./cmd/memosatchel
```

In that disposable desktop session choose a new path outside Git and sync folders.

```sh
bin/memosatchel init "$HOME/.ms-synthetic"
bin/memosatchel owner "$HOME/.ms-synthetic"
```

Type `unlock`, then `home`. Follow the [owner commands](OWNER.md) for synthetic records. Type `lock` or `quit` before locking the desktop. Locking the keyring does not close an already open vault. The macOS clipboard command and relocatable macOS installer are unavailable on Linux.

## Troubleshooting and cleanup

A missing service, busy key operation, locked keyring, ambiguous match or unsupported build denies key access. Verify your session and retry. Preserve the original directory and its matching key. A failed setup may leave a directory or an orphaned item. Never initialize over an existing directory. For recovery use the [encrypted backup procedure](RECOVERY.md). Moving the database alone does not transfer access.

For a disposable fixture, quit the owner. Match the account attribute in the GNOME login keyring to the exact value in that fixture’s `vault.id` under schema `com.memosatchel.vault.v1`. Only remove a confirmed disposable item and its matching fixture. The display label alone is insufficient. Removing the key without a backup can permanently lose access. See [ADR 0015](adr/0015-linux-keyring.md) for limits.
