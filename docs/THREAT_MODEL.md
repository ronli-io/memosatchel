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
