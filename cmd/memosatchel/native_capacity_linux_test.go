package main

import (
	"errors"
	"os"
	"sync"
	"syscall"
	"testing"
)

func TestCapacityTarget(t *testing.T) {
	const backup = "/mnt/ms-backup"
	empty := syscall.Statfs_t{Type: 0x01021994, Bsize: 4096, Blocks: 1024, Bavail: 1024}
	used := empty
	used.Bavail--
	for _, tc := range []struct {
		name, mount string
		dev         uint64
		fs          syscall.Statfs_t
		want        bool
	}{
		{"backup", backup, 4, empty, true},
		{"identity", "/mnt/ms-identity", 4, empty, true},
		{"other mount", "/mnt/ms-fault", 4, empty, false},
		{"subdirectory", backup + "/copies", 4, empty, false},
		{"traversal", backup + "/../ms-backup", 4, empty, false},
		{"device changed", backup, 5, empty, false},
		{"busy", backup, 4, used, false},
		{"unknown geometry", backup, 4, syscall.Statfs_t{}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if capacityTarget(tc.mount, 4, tc.dev, tc.fs) != tc.want {
				t.Fatal("incorrect capacity target verdict")
			}
		})
	}
}

func recoveryTargetPath(mount string) bool {
	return mount == "/mnt/ms-backup" || mount == "/mnt/ms-identity"
}

func capacityTarget(mount string, expected, actual uint64, fs syscall.Statfs_t) bool {
	return recoveryTargetPath(mount) && expected == actual && validRecoveryMount(actual, fs, nil)
}

// Only the disconnected harness has two dedicated, initially empty tmpfs mounts.
// Keep the filler unlinked so closing its descriptor is sufficient to retry.
func fillRecoveryMount(t *testing.T, mount string) func() {
	t.Helper()
	TestRecoveryMounts(t)
	var target syscall.Stat_t
	var fs syscall.Statfs_t
	if !recoveryTargetPath(mount) || syscall.Stat(mount, &target) != nil {
		t.Fatal("expected an isolated recovery mount")
	}
	f, err := os.CreateTemp(mount, "filler-")
	if err != nil {
		t.Fatal("could not create temporary filler")
	}
	release := sync.OnceFunc(func() {
		if f.Close() != nil {
			t.Error("could not release temporary filler")
		}
	})
	t.Cleanup(release)
	if os.Remove(f.Name()) != nil {
		t.Fatal("could not unlink temporary filler")
	}
	fd := int(f.Fd())
	var opened syscall.Stat_t
	if syscall.Fstat(fd, &opened) != nil || syscall.Fstatfs(fd, &fs) != nil ||
		!capacityTarget(mount, target.Dev, opened.Dev, fs) {
		t.Fatal("unexpected filler filesystem")
	}

	// Never derive a write budget from the host's available space.
	const size = 4 << 20
	if n, err := f.Write(make([]byte, size)); err != nil || n != size {
		t.Fatal("unexpected recovery mount capacity")
	}
	if n, err := f.Write([]byte{0}); n != 0 || !errors.Is(err, syscall.ENOSPC) ||
		syscall.Fstatfs(fd, &fs) != nil || fs.Bavail != 0 || fs.Bfree != 0 {
		t.Fatal("expected kernel ENOSPC and no remaining blocks")
	}
	return release
}
