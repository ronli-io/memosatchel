# 0013 • Restart after owner process exit

Accepted 2027-01-01 for local vaults.

A process exit releases a Unix listener but can leave its pathname occupied. Manual removal during ordinary restart invites errors. Blind unlinking can detach a live owner. A separate lock file adds another persistent path to manage.

On macOS and Linux, hold a nonblocking exclusive advisory lock on the open private vault directory for the listener lifetime. The kernel releases it on exit. For compatibility with older listeners, probe an existing same-user 0600 socket without sending data. Only a refused connection permits removal after an identity check. On other platforms preserve any occupied path. Shutdown checks socket identity before removal too.

This assumes a trusted owner account and local filesystem with working advisory locks. Path checks and removal are separate operations. Hostile same-user processes are outside this protection. Unsupported locking, an ambiguous probe or a crash before permission setup can require operator intervention. The lock coordinates listeners only. SQLite handles database transactions independently.

No dependency, database migration, credentials or protocol changes. An older binary may still need manual cleanup of a stale socket.
