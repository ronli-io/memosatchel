PRAGMA user_version=1;
CREATE TABLE connections(id TEXT PRIMARY KEY, token TEXT UNIQUE NOT NULL, space TEXT NOT NULL, reader INTEGER, writer INTEGER, revoked INTEGER DEFAULT 0, expires INTEGER DEFAULT 0);
CREATE TABLE proposals(id TEXT PRIMARY KEY, sender TEXT, nonce TEXT, payload TEXT, state TEXT DEFAULT 'pending', UNIQUE(sender,nonce));
CREATE TABLE records(id TEXT PRIMARY KEY, space TEXT, current INTEGER);
CREATE TABLE revisions(id TEXT, rev INTEGER, body TEXT, updated TEXT, PRIMARY KEY(id,rev));
CREATE TABLE grants(recipient TEXT, id TEXT, rev INTEGER, expires INTEGER, pinned INTEGER, body TEXT NOT NULL, PRIMARY KEY(recipient,id), FOREIGN KEY(id,rev) REFERENCES revisions);
CREATE TABLE events(at INTEGER, recipient TEXT, operation TEXT, decision TEXT, versions TEXT);
