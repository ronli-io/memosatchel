package app

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// Read raw files before opening SQLCipher, which could replay the journal.
func checkInterruptedFiles(t testing.TB, dir string, originalSize int64) {
	t.Helper()
	path := filepath.Join(dir, "vault.db")
	db, err := os.ReadFile(path)
	if err != nil {
		t.Fatal("missing or unreadable interrupted database")
	}
	journal, err := os.ReadFile(path + "-journal")
	if err != nil {
		t.Fatal("missing or unreadable rollback journal")
	}
	if err = interruptedArtifacts(db, journal, originalSize); err != nil {
		t.Fatal(err)
	}
}

// Size and header checks distinguish a spill from a buffered transaction.
// The subsequent real reopen verifies recovery.
func interruptedArtifacts(db, journal []byte, originalSize int64) error {
	if originalSize <= 0 || int64(len(db)) <= originalSize {
		return errors.New("no database growth before interruption")
	}
	if len(journal) <= 512 || bytes.Equal(journal[:8], make([]byte, 8)) {
		return errors.New("incomplete rollback journal")
	}
	for _, marker := range []string{"SQLite format", "private item0", "dispatch item0", "warehouse"} {
		if bytes.Contains(db, []byte(marker)) || bytes.Contains(journal, []byte(marker)) {
			return errors.New("plaintext marker in interrupted files")
		}
	}
	return nil
}

func TestInterruptedArtifacts(t *testing.T) {
	db := make([]byte, 1024)
	journal := make([]byte, 513)
	journal[7] = 1
	for _, tc := range []struct {
		name        string
		db, journal []byte
		valid       bool
	}{
		{"spill", db, journal, true},
		{"missing database", nil, journal, false},
		{"unchanged size", db[:512], journal, false},
		{"missing journal", db, nil, false},
		{"truncated journal", db, journal[:512], false},
		{"zero header", db, make([]byte, 513), false},
		{"private revision", append(bytes.Clone(db), "private item0"...), journal, false},
		{"approved wording", db, append(bytes.Clone(journal), "dispatch item0"...), false},
		{"label", append(bytes.Clone(db), "warehouse"...), journal, false},
		{"database header", append([]byte("SQLite format 3\x00"), db...), journal, false},
		{"journal page header", db, append(bytes.Clone(journal), "SQLite format 3\x00"...), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if (interruptedArtifacts(tc.db, tc.journal, 512) == nil) != tc.valid {
				t.Fatal("unexpected artifact classification")
			}
		})
	}
}
