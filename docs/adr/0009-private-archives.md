# ADR 0009 • Local transcript retention

2027-01-01 • Proposed for human review

Keep structured imports unchanged. A separate bounded transcript file requires an owner-selected destination, expiry and confirmation. Use the existing encrypted SQLCipher database, avoiding a second key lifecycle or a plaintext staging directory. Keep full text out of fact search, model tools, automatic capture and portable snapshots. Restrict retrieval to an explicit one-shot owner permission tied to the current unlock. There is no archive permission on model connections.

Choose a maximum of 365 days for this pilot. Expiry is exclusive. Deny reads at expiry and purge using the vault's existing transaction lifecycle. An idle or locked vault retains encrypted bytes until a successful cleanup. A background service would add another process and key-access path.

Record evidence explicitly per archive and record revision. Removing the last current source either flags the retained claim and withdraws existing grants, or deletes the record after explicit preview and confirmation. Keep later corrections and facts with other evidence. One transaction covers transcript, linked records, search, disclosure and audit changes. A failed operation rolls back.

Schema 6 adds archives, links and unsupported revision markers. Existing vaults start without archives. The protected pre-upgrade copy is the rollback path. Portable recovery omits archives, links and flags. Human review remains necessary for authorization and retention decisions before publishing.
