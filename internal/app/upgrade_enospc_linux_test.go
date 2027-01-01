package app

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/storage"
)

func TestFaultFilesystem(t *testing.T) {
	for _, tc := range []struct {
		name string
		path string
		fs   syscall.Statfs_t
		want bool
	}{
		{"isolated", "/mnt/ms-fault", syscall.Statfs_t{Type: 0x01021994, Bsize: 4096, Blocks: 4096}, true},
		{"wrong path", "/tmp", syscall.Statfs_t{Type: 0x01021994, Bsize: 4096, Blocks: 4096}, false},
		{"wrong type", "/mnt/ms-fault", syscall.Statfs_t{Type: 0xef53, Bsize: 4096, Blocks: 4096}, false},
		{"unbounded", "/mnt/ms-fault", syscall.Statfs_t{Type: 0x01021994, Bsize: 4096}, false},
		{"oversized", "/mnt/ms-fault", syscall.Statfs_t{Type: 0x01021994, Bsize: 4096, Blocks: 4097}, false},
		{"invalid geometry", "/mnt/ms-fault", syscall.Statfs_t{Type: 0x01021994, Blocks: 4096}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if validFaultFilesystem(tc.path, tc.fs) != tc.want {
				t.Fatal("unexpected filesystem admission")
			}
		})
	}
}

const faultBytes = 16 << 20

func validFaultFilesystem(path string, fs syscall.Statfs_t) bool {
	const tmpfsMagic = 0x01021994
	return path == "/mnt/ms-fault" && fs.Type == tmpfsMagic &&
		fs.Bsize > 0 && fs.Blocks > 0 && faultBytes%fs.Bsize == 0 &&
		fs.Blocks == faultBytes/uint64(fs.Bsize)
}

// Only use a dedicated, empty tmpfs. Never fall back to a host temporary
// directory or try to fill a filesystem based on its reported free space.
func TestUpgradeENOSPC(t *testing.T) {
	root := os.Getenv("MS_TEST_TMPFS")
	if root == "" {
		t.Skip("requires an isolated 16 MiB tmpfs")
	}
	var fs syscall.Statfs_t
	if root != "/mnt/ms-fault" || syscall.Statfs(root, &fs) != nil || !validFaultFilesystem(root, fs) {
		t.Fatal("expected dedicated 16 MiB tmpfs at /mnt/ms-fault")
	}
	resolved, err := filepath.EvalSymlinks(root)
	if err != nil || resolved != root {
		t.Fatal("invalid fault mount path")
	}
	var mount, parent syscall.Stat_t
	if syscall.Stat(root, &mount) != nil || syscall.Stat(filepath.Dir(root), &parent) != nil || mount.Dev == parent.Dev {
		t.Fatal("fault path must be a separate mount")
	}
	for _, reserve := range []int64{0, 128 << 10} {
		t.Run(fmt.Sprintf("available_%d", reserve), func(t *testing.T) {
			entries, err := os.ReadDir(root)
			if err != nil || len(entries) != 0 || syscall.Statfs(root, &fs) != nil || fs.Bavail != fs.Blocks {
				t.Fatal("fault mount must be empty")
			}
			dir, err := os.MkdirTemp(root, "upgrade-")
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := os.RemoveAll(dir); err != nil {
					t.Error(err)
				}
			}()
			const count = 4096
			v := New(dir)
			defer v.Lock()
			key := make([]byte, 32)
			rand.Read(key)
			defer clear(key)
			seedUpgrade(t, v, key, count, "")
			reader, err := v.Bind("B")
			if err != nil {
				t.Fatal("bind synthetic reader")
			}
			v.Lock()
			filler := filepath.Join(dir, "filler")
			fillTmpfs(t, filler, reserve)
			err = v.Unlock(key, false)
			if !errors.Is(err, ErrUnlockFull) || v.Unlocked() {
				t.Fatalf("expected storage-full failure and locked vault, got %T", err)
			}
			if got, err := v.Recall(reader.token, domain.Recall{Query: "item0"}); !errors.Is(err, domain.ErrLocked) || len(got.Items) != 0 {
				t.Fatal("failed upgrade exposed a record")
			}
			if err := os.Remove(filler); err != nil {
				t.Fatal(err)
			}
			db, err := storage.Open(filepath.Join(dir, "vault.db"), key, false)
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			verifyLegacyRollback(t, db, count)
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

func fillTmpfs(t *testing.T, path string, reserve int64) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var fs syscall.Statfs_t
	if syscall.Fstatfs(int(f.Fd()), &fs) != nil || !validFaultFilesystem(filepath.Dir(filepath.Dir(path)), fs) {
		t.Fatal("unexpected filler filesystem")
	}
	block := make([]byte, 64<<10)
	var written int64
	for range faultBytes / len(block) {
		n, err := f.Write(block)
		written += int64(n)
		if errors.Is(err, syscall.ENOSPC) {
			if written <= reserve {
				t.Fatal("insufficient fixture headroom")
			}
			if err := f.Truncate(written - reserve); err != nil {
				t.Fatal(err)
			}
			if syscall.Fstatfs(int(f.Fd()), &fs) != nil || fs.Bavail*uint64(fs.Bsize) != uint64(reserve) {
				t.Fatal("unexpected remaining capacity")
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Fatal("filler did not reach ENOSPC within test budget")
}
