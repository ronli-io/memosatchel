# 0015 • Linux key custody with GNOME Keyring

2027-01-01 • Proposed for independent human review

The Linux synthetic harness exercises SQLCipher but cannot preserve an owner key across processes. For M2-01 add an explicit `libsecret` build tag on Linux with cgo. Keep macOS Keychain and the default unsupported Linux build unchanged. No new Go module or network service.

Use native libsecret-1 on a trusted local session bus. Require an established encrypted [Secret Service session](https://gnome.pages.gitlab.gnome.org/libsecret/method.Service.get_session_algorithms.html) and the unlocked GNOME login collection. Neither a volatile session collection nor an arbitrary default alias is acceptable. Do not ask the service to unlock or create a collection. Acquire a fresh proxy per operation to avoid reusing stale item state. Request cancellation after ten seconds. Cancellation is cooperative and cannot prove rollback of an in-flight operation.

The lookup attributes are schema `com.memosatchel.vault.v1` and an opaque account ID. [Search all matches](https://gnome.pages.gitlab.gnome.org/libsecret/method.Collection.search_sync.html). Read and delete require exactly one unlocked item. Read requires exactly 32 binary bytes. Creation requires zero matches and [no replace flag](https://gnome.pages.gitlab.gnome.org/libsecret/flags.ItemCreateFlags.html). A nonblocking advisory lock on a private directory in the trusted per-user runtime directory serializes cooperating processes. This directory stores no secret. A busy lock, malformed item or ambiguous result denies access. No secret is passed as an argument or environment variable. The owner process alone invokes the adapter.

The user must protect the login keyring with a nonempty password and trust the desktop session, bus and daemon. The client cannot attest at-rest encryption or exclude other software running as that user. Item labels and account IDs are metadata. Memory erasure in desktop services, native libraries, swap and crash dumps is outside the application guarantee. The operating system may leave an item after an interrupted creation. Inspect the matching account before manual cleanup.

Alternatives included invoking a password CLI, using a volatile kernel keyring or storing keys beside the database. These complicate non-replacing binary operations, fail persistence requirements or remove the storage boundary. Direct libsecret adds a native build dependency and limits this experiment to a specific desktop configuration.

The database and backup schemas are unchanged. Existing macOS vaults cannot be opened using an unrelated Linux keyring. Use a reviewed encrypted backup and independent recovery material for transfer. Retain the original on rollback. A Linux binary without the tag cannot unlock this vault.
