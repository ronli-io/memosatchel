package app

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/storage"
)

const crashExit = 86

func TestMigrationInterruption(t *testing.T) {
	const count = interruptedRecords
	for _, stage := range []string{"before-commit", "after-commit"} {
		t.Run(stage, func(t *testing.T) {
			v, key := interruptedUpgrade(t, stage)
			path := filepath.Join(v.dir, "vault.db")
			// Inspect the recovered version directly so automatic migration cannot
			// mask an incomplete rollback or the loss of a committed transaction.
			db, err := storage.Open(path, key, false)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			if stage == "before-commit" {
				verifyLegacyRollback(t, db, count)
			} else {
				var version int
				if db.QueryRow("pragma user_version").Scan(&version) != nil || version != 8 {
					t.Fatal("lost committed upgrade")
				}
			}
			if err := db.Close(); err != nil {
				t.Fatal(err)
			}
			for range 2 {
				if err := v.Unlock(key, false); err != nil {
					t.Fatal(err)
				}
				verifyUpgrade(t, v, count, "")
				v.Lock()
			}
		})
	}
}

const interruptedRecords = 4096

func interruptedUpgrade(t testing.TB, stage string) (*Vault, []byte) {
	t.Helper()
	const count = interruptedRecords
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	rand.Read(key)
	t.Cleanup(func() { clear(key) })
	v := New(dir)
	t.Cleanup(v.Lock)
	seedUpgrade(t, v, key, count, "")
	v.Lock()
	path := filepath.Join(dir, "vault.db")
	original, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestMigrationCrashChild$")
	cmd.Dir = dir
	cmd.Env = []string{"MS_TEST_CRASH_STAGE=" + stage}
	cmd.Stdin = bytes.NewReader(key)
	var exit *exec.ExitError
	if err := cmd.Run(); ctx.Err() != nil || !errors.As(err, &exit) || exit.ExitCode() != crashExit {
		t.Fatalf("child failed to reach %s interruption: %v", stage, err)
	}
	if stage == "before-commit" {
		checkInterruptedFiles(t, dir, original.Size())
	}

	return v, key
}

func BenchmarkInterruptedUpgrade(b *testing.B) {
	for _, stage := range []string{"before-commit", "after-commit"} {
		b.Run(stage, func(b *testing.B) {
			var elapsed time.Duration
			for range b.N {
				v, key := interruptedUpgrade(b, stage)
				start := time.Now()
				err := v.Unlock(key, false)
				elapsed += time.Since(start)
				if err != nil {
					b.Fatal(err)
				}
				verifyUpgrade(b, v, interruptedRecords, "")
				v.Lock()
				clear(key)
				if err := os.RemoveAll(v.dir); err != nil {
					b.Fatal(err)
				}
			}
			// Include fixture work in calibration to bound the number of subprocesses.
			b.ReportMetric(float64(elapsed)/float64(b.N), "ns/op")
		})
	}
}

// The parent supplies a new fixture as the working directory and sends its
// random key only through stdin. Exit without running any Go or SQLite cleanup.
func TestMigrationCrashChild(t *testing.T) {
	stage := os.Getenv("MS_TEST_CRASH_STAGE")
	if stage == "" {
		return
	}
	if stage != "before-commit" && stage != "after-commit" {
		t.Fatal("invalid interruption")
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(os.Stdin, key); err != nil {
		t.Fatal("missing key")
	}
	path, err := filepath.Abs("vault.db")
	if err != nil {
		t.Fatal("fixture path")
	}
	db, err := storage.Open(path, key, false)
	clear(key)
	if err != nil {
		t.Fatal("fixture open")
	}
	defer db.Close()
	var version int
	if db.QueryRow("pragma user_version").Scan(&version) != nil || version != 7 {
		t.Fatal("fixture version")
	}
	// Force dirty pages out before commit without altering production settings.
	if _, err = db.Exec("pragma cache_size=16; pragma cache_spill=on"); err != nil {
		t.Fatal("page cache")
	}
	tx, err := db.Begin()
	if err != nil {
		t.Fatal("begin upgrade")
	}
	defer tx.Rollback()
	if migrate(tx) != nil || tx.QueryRow("pragma user_version").Scan(&version) != nil || version != 8 {
		t.Fatal("migration")
	}
	if stage == "after-commit" && tx.Commit() != nil {
		t.Fatal("commit")
	}
	os.Exit(crashExit)
}
