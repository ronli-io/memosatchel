# Initial threat model

| Boundary | Risk | Control to test |
| --- | --- | --- |
| Model to vault | Fabricated identity, injected commands | Bind identity outside arguments. No owner tools. Treat returned content as inert data. |
| Index to recipient | Private wording or cross-project leaks | Index approved variants only. Recheck grant and revision before sending. |
| Storage to disk | Unlocked journal, debug log, recovery material | Check storage mode, key separation, lock behavior and synthetic markers. |
| Owner to cloud client | Recipient keeps a result | Preview exact text. Warn that revocation affects future calls only. |
| Contributor to release | Untrusted code receives deployment access | Separate read-only verification from protected promotion. |
| Imported conversation to inference | Secrets, stale data or malicious instructions | Opt in per source, screen locally and isolate proposed changes from grants. |

An unrestricted agent running as the owner, a compromised unlocked machine and a malicious binary can exceed these controls. Require isolation for untrusted tools. Review this model when adding a new trust boundary.

## M1 limitations

The OS account and foreground terminal authenticate the owner. The Keychain service is com.memosatchel.vault.v1. Bearer files in the 0700 directory are plaintext and usable by any software with the same access. Separate clients exercise credential scopes, without sandboxing the host apps. Owner review displays quoted untrusted proposal text on the terminal. Terminal history, clipboard sync, crash dumps, swap, native libraries and memory remnants are outside the marker tests. Closing handles does not guarantee erasure of Go strings or native buffers.

Access is serialized at the vault transaction. A response authorized before a lock or revoke can still arrive afterwards. A new call must pass live checks. Grant wording is authoritative. FTS rows must agree with the live grant, space and revision before selection. Encrypted activity metadata includes identifiers. Automatic retention and deletion are outstanding.
