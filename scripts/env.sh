# Source from the repository root. Select SQLCipher before the system SQLite.
cipher=$(brew --prefix sqlcipher)
export CGO_ENABLED=1 GOFLAGS=-tags=libsqlite3
export CGO_CFLAGS="-I$cipher/include/sqlcipher"
export CGO_LDFLAGS="-L$cipher/lib -lsqlcipher"
