# 0017 • Owner-hosted device handoff over existing SSH

2027-01-02 • Proposed for human security review

The owner moved encrypted remote storage, retrieval and updates into the first release. Our implementation choice is one authoritative vault on a user-controlled computer. Classification and managed infrastructure remain deferred. The transport is an opt-in extension of local MCP stdio on a trusted client device. It does not replace the [separate HTTPS and OAuth requirements](0004-remote-boundary.md) for cloud-hosted connectors.

Use the existing system SSH client and an administrator-reviewed restricted key on a pre-existing SSH host. The application never enables a listener or writes access files. A fixed command selects a helper, vault, connection and SHA-256 fingerprint of the random connection credential. The pin prevents a restored connection with the same name inheriting a pairing. It is not authentication. SSH authenticates the device and host. An exact marker is required and is never executed. Only MCP passes over the stream. The vault rechecks live authority. A separate local socket operation always requires manual proposal review, including with local automatic capture active. Edits still need a live grant and current revision. No model-facing owner methods or schema changes.

Compared with a synchronized database file this avoids concurrent writers, stale replicas and key distribution. Compared with a managed service it avoids operator custody but requires reachable hardware and an unlocked owner process. Both endpoints see authorized plaintext. An account compromise, unsafe startup files, unrestricted key copy or writable helper path can defeat isolation. The existing SSH service, its administrators, system software and physical devices must be trusted. The desktop’s generated configuration is a preview and cannot inspect actual sshd policy.

Use a separate account and key per trust boundary. Review [pairing and removal](../DEVICES.md) on disposable hardware. Revoke each connection before removing its authorized key line or rolling back the helper. No database migration. Human approval and external client evidence remain open.
