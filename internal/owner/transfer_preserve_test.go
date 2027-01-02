package owner

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

const preservedMarker = "synthetic pre-existing file"

// Simulate another file taking the output's name before error cleanup.
// Keep the original inode alive so it cannot be recycled as the replacement.
type replacedTransferFile struct {
	transferFile
	path      string
	failWrite bool
}

func (f replacedTransferFile) Write(p []byte) (int, error) {
	if f.failWrite {
		return 0, syscall.EIO
	}
	return f.transferFile.Write(p)
}

func (f replacedTransferFile) Close() error {
	if err := f.transferFile.Close(); err != nil {
		return err
	}
	if err := os.Rename(f.path, f.path+".moved"); err != nil {
		return err
	}
	if err := os.WriteFile(f.path, []byte(preservedMarker), 0600); err != nil {
		return err
	}
	if f.failWrite {
		return nil
	}
	return syscall.EIO
}

func TestBackupPreservesOtherFiles(t *testing.T) {
	c := testConsole(t)
	for _, tc := range []struct {
		name                          string
		identity, existing, failWrite bool
	}{
		{"existing archive", false, true, false},
		{"existing identity", true, true, false},
		{"archive replaced on close", false, false, false},
		{"identity replaced on close", true, false, false},
		{"archive replaced after failed write", false, false, true},
		{"identity replaced after failed write", true, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			archive := filepath.Join(t.TempDir(), "copy.age")
			key := filepath.Join(t.TempDir(), "copy.agekey")
			protected := archive
			if tc.identity {
				protected = key
			}
			var want error = syscall.EIO
			if tc.existing {
				want = os.ErrExist
				if os.WriteFile(protected, []byte(preservedMarker), 0600) != nil {
					t.Fatal("cannot prepare existing file")
				}
			}
			create := func(path string) (transferFile, error) {
				f, err := createTransferFile(path)
				if err != nil || tc.existing || path != protected {
					return f, err
				}
				return replacedTransferFile{f, path, tc.failWrite}, nil
			}
			message, err := c.saveWith([]string{"backup", archive, key}, create)
			if message != "" || !errors.Is(err, want) {
				t.Fatal("expected backup failure without success message")
			}
			if data, err := os.ReadFile(protected); err != nil || string(data) != preservedMarker {
				t.Fatal("unrelated output removed or modified")
			}
			if tc.identity {
				if _, err := os.Lstat(archive); !os.IsNotExist(err) {
					t.Fatal("failed archive not cleaned up")
				}
			} else if tc.existing || tc.failWrite {
				if _, err := os.Lstat(key); !os.IsNotExist(err) {
					t.Fatal("unexpected identity after archive creation or write failure")
				}
			}
		})
	}
}

// The symlink still resolves to the original inode. A following Stat would
// wrongly accept it even though the intended output name was replaced.
type relinkedTransferFile struct {
	transferFile
	path string
}

func (f relinkedTransferFile) Close() error {
	if err := f.transferFile.Close(); err != nil {
		return err
	}
	moved := f.path + ".moved"
	if err := os.Rename(f.path, moved); err != nil {
		return err
	}
	return os.Symlink(moved, f.path)
}

func TestTransferRefusesReplacedSymlink(t *testing.T) {
	c := testConsole(t)
	for _, target := range []string{"archive", "identity", "export"} {
		t.Run(target, func(t *testing.T) {
			archive := filepath.Join(t.TempDir(), "archive.age")
			identity := filepath.Join(t.TempDir(), "identity.agekey")
			args := []string{"backup", archive, identity}
			path := archive
			switch target {
			case "identity":
				path = identity
			case "export":
				path = filepath.Join(t.TempDir(), "transfer.memosatchel.json")
				args = []string{"export", "PLAINTEXT", path}
			}
			msg, err := c.saveWith(args, func(name string) (transferFile, error) {
				f, err := createTransferFile(name)
				if err != nil || name != path {
					return f, err
				}
				return relinkedTransferFile{f, name}, nil
			})
			if msg != "" || !errors.Is(err, errTransferFinalize) {
				t.Fatal("replaced output reported as successful")
			}
			if dest, err := os.Readlink(path); err != nil || dest != path+".moved" {
				t.Fatal("replacement link was changed")
			}
		})
	}
}

// The identity is closed before the archive starts its final sync.
type moveCompletedIdentity struct {
	transferFile
	identity string
}

func (f moveCompletedIdentity) Sync() error {
	if err := f.transferFile.Sync(); err != nil {
		return err
	}
	if err := os.Rename(f.identity, f.identity+".moved"); err != nil {
		return err
	}
	return os.WriteFile(f.identity, []byte(preservedMarker), 0600)
}

func TestBackupRechecksCompletedIdentity(t *testing.T) {
	c := testConsole(t)
	archive := filepath.Join(t.TempDir(), "copy.age")
	identity := filepath.Join(t.TempDir(), "copy.agekey")
	msg, err := c.saveWith([]string{"backup", archive, identity}, func(path string) (transferFile, error) {
		f, err := createTransferFile(path)
		if err != nil || path != archive {
			return f, err
		}
		return moveCompletedIdentity{f, identity}, nil
	})
	if msg != "" || !errors.Is(err, errTransferFinalize) {
		t.Fatal("backup accepted a changed identity during archive sync")
	}
	if data, err := os.ReadFile(identity); err != nil || string(data) != preservedMarker {
		t.Fatal("replacement identity changed")
	}
}
