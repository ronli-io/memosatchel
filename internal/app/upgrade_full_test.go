package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/storage"
)

func TestUpgradeDiskFull(t *testing.T) {
	const count = 4096
	for _, extra := range []int{0, 8} {
		t.Run(fmt.Sprintf("extra_pages_%d", extra), func(t *testing.T) {
			dir := t.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			v := New(dir)
			defer v.Lock()
			key := make([]byte, 32)
			rand.Read(key)
			defer clear(key)
			seedUpgrade(t, v, key, count, "")
			reader, err := v.Bind("B")
			if err != nil {
				t.Fatal("reader")
			}
			v.Lock()
			path := filepath.Join(dir, "vault.db")
			db, err := storage.Open(path, key, false)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			// The page budget is scoped to the single open SQLCipher connection.
			var pages, limit int
			if db.QueryRow("pragma page_count").Scan(&pages) != nil || pages <= 0 {
				t.Fatal("page count")
			}
			if db.QueryRow(fmt.Sprintf("pragma max_page_count=%d", pages+extra)).Scan(&limit) != nil || limit != pages+extra {
				t.Fatal("page limit")
			}
			v.mu.Lock()
			err = v.finishOpen(db, false, false)
			v.mu.Unlock()
			if !errors.Is(err, ErrUnlockFull) || v.Unlocked() || db.Ping() == nil {
				t.Fatalf("expected storage-full failure and closed handles, got %T", err)
			}
			if got, e := v.Recall(reader.token, domain.Recall{Query: "item0"}); !errors.Is(e, domain.ErrLocked) || len(got.Items) != 0 {
				t.Fatal("failed migration exposed a record")
			}
			// Inspect the on-disk state without triggering another migration.
			old, err := storage.Open(path, key, false)
			if err != nil {
				t.Fatal(err)
			}
			defer old.Close()
			verifyLegacyRollback(t, old, count)
			if err = old.Close(); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err = v.Unlock(key, false); err != nil {
					t.Fatal(err)
				}
				verifyUpgrade(t, v, count, "")
				v.Lock()
			}
		})
	}
}
