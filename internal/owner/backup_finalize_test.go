package owner

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// Inject a late error only after the real operation succeeds. Do not copy
// archive or identity bytes into the test driver.
type finalizeFaultFile struct {
	transferFile
	syncErr, closeErr error
	syncs, closes     int
}

func (f *finalizeFaultFile) Sync() error {
	f.syncs++
	if err := f.transferFile.Sync(); err != nil {
		return err
	}
	return f.syncErr
}

func (f *finalizeFaultFile) Close() error {
	f.closes++
	if err := f.transferFile.Close(); err != nil {
		return err
	}
	return f.closeErr
}

func TestBackupFinalization(t *testing.T) {
	c := testConsole(t)
	if _, err := c.command("add Inventory decision - 0 synthetic backup"); err != nil {
		t.Fatal("fixture creation failed")
	}
	for _, tc := range []struct {
		name  string
		cause error
		hint  string
	}{
		{"capacity", syscall.ENOSPC, backupCapacityHint},
		{"io", syscall.EIO, "Backup could not be finalized"},
	} {
		for _, target := range []string{"identity", "archive"} {
			for _, op := range []string{"sync", "close"} {
				t.Run(target+"/"+op+"/"+tc.name, func(t *testing.T) {
					checkFinalizationFault(t, c, target, op, tc.cause, tc.hint)
				})
			}
		}
	}
}

func checkFinalizationFault(t *testing.T, c *console, target, op string, cause error, wantHint string) {
	t.Helper()
	archive := filepath.Join(t.TempDir(), "private-marker.age")
	key := filepath.Join(t.TempDir(), "private-marker.agekey")
	faultPath := key
	if target == "archive" {
		faultPath = archive
	}
	files := map[string]*finalizeFaultFile{}
	create := func(path string) (transferFile, error) {
		raw, err := createTransferFile(path)
		if err != nil {
			return nil, err
		}
		f := &finalizeFaultFile{transferFile: raw}
		files[path] = f
		if path == faultPath {
			fault := &os.PathError{Op: op, Path: path, Err: cause}
			if op == "sync" {
				f.syncErr = fault
			} else {
				f.closeErr = fault
			}
		}
		return f, nil
	}
	message, err := c.saveWith([]string{"backup", archive, key}, create)
	if message != "" || !errors.Is(err, cause) {
		t.Fatal("missing finalization failure or unexpected success message")
	}
	hint := commandFailure(backupFailure(err))
	if !strings.Contains(hint, wantHint) || strings.Contains(hint, "private-marker") {
		t.Fatal("missing or unsanitized owner guidance")
	}
	for _, path := range []string{archive, key} {
		f := files[path]
		if f == nil || f.closes != 1 {
			t.Fatal("each output must close once")
		}
		if (path == key || target == "archive") && f.syncs != 1 {
			t.Fatal("missing or repeated output sync")
		}
		info, err := os.Lstat(path)
		if target == "archive" && path == key {
			if err != nil || !info.Mode().IsRegular() || info.Mode().Perm() != 0600 || info.Size() == 0 {
				t.Fatal("expected completed private identity")
			}
		} else if !errors.Is(err, os.ErrNotExist) {
			t.Fatal("failed output remained")
		}
	}
}
