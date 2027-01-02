# 0016 • Native macOS owner window

2027-01-02 • Proposed for independent human review

Phase one needs a testable workflow for saving a private fact, granting distinct wording and checking what one recipient can find. Link the SwiftUI owner window directly to the Go application as a C archive. Only the in-process window can send typed owner actions. There is no web view, browser bridge, inbound URL scheme, stdin owner protocol or new network listener. The existing local stdio adapter and owner CLI remain separate executables. The practice vault has no socket.

Trust the local login session and binary. The desktop has owner authority, including access to current private wording and untrusted suggestions. Render those as plain text, separate outbound drafting from private edits, and require a second action to grant. Approving a proposal only saves it privately. Use the same vault methods and transactional checks as the CLI. No added model operations. A lock closes the owner listener, clears visible state and closes the database. It cannot retract disclosures or guarantee erasure of all native and Go buffers.

Alternatives included a loopback web service, a child process accepting commands and automating the terminal. These add a channel to authenticate, pass owner material across process boundaries or conflict with the interactive terminal rule. Native code adds an Apple toolchain requirement and a new trusted owner surface. Application calls are synchronous for a single local owner. Large operations may briefly delay the window and timer. No network dependency or new Go module.

No schema migration. The Mac app uses a dedicated directory in Application Support and the existing Keychain service. It never automatically selects a CLI vault. Quit the app before using the CLI on that directory. To roll back, keep the directory and key, use a compatible CLI and consult the recovery guide. Removing the app does not remove the vault. Require human review before merging the owner boundary or distributing a build.
