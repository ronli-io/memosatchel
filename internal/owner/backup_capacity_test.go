package owner

import (
	"errors"
	"io"
	"os"
	"syscall"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

const backupCapacityHint = "Backup failed. Check free space and storage limits for the vault, backup and recovery key. Keep previous backups and retry with new paths."

func TestBackupFailure(t *testing.T) {
	const generic = "Denied or unavailable. Check lock, command and revision."
	wrapped := func(err error) error {
		return &os.PathError{Op: "write", Path: "synthetic-private-marker", Err: err}
	}
	for _, tc := range []struct {
		name string
		err  error
		full bool
	}{
		{"success", nil, false},
		{"history", app.ErrHistory, false},
		{"permission", wrapped(syscall.EACCES), false},
		{"message only", errors.New("synthetic-private-marker: no space left on device"), false},
		{"full", syscall.ENOSPC, true},
		{"quota", syscall.EDQUOT, true},
		{"wrapped full", wrapped(syscall.ENOSPC), true},
		{"wrapped quota", wrapped(syscall.EDQUOT), true},
		{"joined full", errors.Join(wrapped(syscall.EIO), wrapped(syscall.ENOSPC)), true},
		{"joined quota", errors.Join(wrapped(syscall.EDQUOT), wrapped(syscall.EIO)), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := backupFailure(tc.err)
			if !tc.full {
				if got != tc.err {
					t.Fatal("unexpected change to unrelated failure")
				}
				return
			}
			if commandFailure(got) != backupCapacityHint || commandFailure(tc.err) != generic {
				t.Fatal("capacity hint must be sanitized and specific to backups")
			}
		})
	}
}

// Reject the write without retaining any recovery material.
type failedBackupWriter struct{ err error }

func (w failedBackupWriter) Write([]byte) (int, error) { return 0, w.err }

func TestBackupCapacityWriters(t *testing.T) {
	c := testConsole(t)
	full := failedBackupWriter{&os.PathError{Op: "write", Path: "synthetic-private-marker", Err: syscall.ENOSPC}}
	for _, tc := range []struct {
		name              string
		archive, identity io.Writer
	}{
		{"identity", io.Discard, full},
		{"archive", full, io.Discard},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := c.vault.Backup(tc.archive, tc.identity)
			if !errors.Is(err, syscall.ENOSPC) || commandFailure(backupFailure(err)) != backupCapacityHint {
				t.Fatal("capacity failure lost or not sanitized")
			}
		})
	}
}

func TestBackupDirectoryFailure(t *testing.T) {
	c := testConsole(t)
	dir := t.TempDir()
	for _, missing := range []string{"archive", "identity"} {
		t.Run(missing, func(t *testing.T) {
			archive, identity := dir, dir
			if missing == "archive" {
				archive += "/missing"
			} else {
				identity += "/missing"
			}
			message, err := c.command("backup " + archive + "/copy.age " + identity + "/key.agekey")
			if message != "" || !errors.Is(err, os.ErrNotExist) || commandFailure(err) != "Denied or unavailable. Check lock, command and revision." {
				t.Fatal("expected filesystem cause with generic terminal output")
			}
		})
	}
}
