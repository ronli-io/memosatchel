package storage

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestEncryptedFTS(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "vault.db")
	key := make([]byte, 32)
	rand.Read(key)
	db, e := Open(path, key, true)
	if e != nil {
		t.Fatal(e)
	}
	marker := "canaryMarker837482"
	check := func() {
		files, _ := os.ReadDir(dir)
		for _, f := range files {
			b, e := os.ReadFile(filepath.Join(dir, f.Name()))
			if e != nil || bytes.Contains(b, []byte(marker)) || bytes.HasPrefix(b, []byte("SQLite format")) {
				t.Fatal("unsafe artifact")
			}
		}
	}
	if _, e = db.Exec("create virtual table probe using fts5(body); insert into probe values(?)", marker); e != nil {
		t.Fatal(e)
	}
	tx, e := db.Begin()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = tx.Exec("delete from probe"); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(path + "-journal"); e != nil {
		t.Fatal(e)
	}
	check()
	if e = tx.Rollback(); e != nil {
		t.Fatal(e)
	}
	db.Close()
	check()
	if _, e = Open(path, make([]byte, 32), false); e == nil {
		t.Fatal("wrong key")
	}
	db, e = Open(path, key, false)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var count int
	if e = db.QueryRow("select count(*) from probe where probe match ?", marker).Scan(&count); e != nil || count != 1 {
		t.Fatal("missing encrypted index", e)
	}
}
