package main

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestRecoveryMountGuard(t *testing.T) {
	empty := syscall.Statfs_t{Type: 0x01021994, Bsize: 4096, Blocks: 1024, Bavail: 1024}
	seen := map[uint64]bool{1: true, 2: true, 3: true}
	for _, tc := range []struct {
		name string
		dev  uint64
		fs   syscall.Statfs_t
		want bool
	}{
		{"empty tmpfs", 4, empty, true},
		{"same as tmp", 1, empty, false},
		{"same as parent", 2, empty, false},
		{"same as other mount", 3, empty, false},
		{"wrong type", 4, syscall.Statfs_t{Type: 0xef53, Bsize: 4096, Blocks: 1024, Bavail: 1024}, false},
		{"oversized", 4, syscall.Statfs_t{Type: 0x01021994, Bsize: 4096, Blocks: 1025, Bavail: 1025}, false},
		{"in use", 4, syscall.Statfs_t{Type: 0x01021994, Bsize: 4096, Blocks: 1024, Bavail: 1023}, false},
		{"zero block size", 4, syscall.Statfs_t{Type: 0x01021994, Blocks: 1024, Bavail: 1024}, false},
		{"unbounded", 4, syscall.Statfs_t{Type: 0x01021994, Bsize: 4096}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if validRecoveryMount(tc.dev, tc.fs, seen) != tc.want {
				t.Fatal("unexpected recovery mount verdict")
			}
		})
	}
}

func validRecoveryMount(dev uint64, fs syscall.Statfs_t, seen map[uint64]bool) bool {
	const tmpfsMagic = 0x01021994
	const size = 4 << 20
	return !seen[dev] && fs.Type == tmpfsMagic && fs.Bsize > 0 &&
		size%fs.Bsize == 0 && fs.Blocks == size/uint64(fs.Bsize) && fs.Bavail == fs.Blocks
}

// The harness requires an explicit pass before creating either recovery file.
func TestRecoveryMounts(t *testing.T) {
	if os.Getenv("MS_TEST_ISOLATED") != "1" || os.Getenv("MS_TEST_SECRET_SERVICE") != "1" || os.Geteuid() != 65534 {
		t.Skip("requires the isolated Linux recovery harness")
	}
	if _, err := os.Stat("/.dockerenv"); err != nil {
		t.Fatal("expected disposable container")
	}
	seen := make(map[uint64]bool)
	for _, path := range []string{"/tmp", "/mnt", "/mnt/ms-backup", "/mnt/ms-identity"} {
		resolved, err := filepath.EvalSymlinks(path)
		var info syscall.Stat_t
		if err != nil || resolved != path || syscall.Stat(path, &info) != nil {
			t.Fatal("invalid recovery mount path")
		}
		if path != "/tmp" && path != "/mnt" {
			var fs syscall.Statfs_t
			if syscall.Statfs(path, &fs) != nil || !validRecoveryMount(info.Dev, fs, seen) {
				t.Fatal("expected a separate empty 4 MiB tmpfs")
			}
			if entries, err := os.ReadDir(path); err != nil || len(entries) != 0 {
				t.Fatal("expected empty recovery directory")
			}
		}
		seen[info.Dev] = true
	}
}
