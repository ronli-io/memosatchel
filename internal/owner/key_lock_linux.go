//go:build linux && cgo && libsecret

package owner

import (
	"os"
	"path/filepath"
	"syscall"
)

// Serialize search and creation across cooperating processes. Keep directory
// descriptors open during traversal. No key material is written here.
func lockKeyRuntime(dir string) (int, error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return -1, syscall.EINVAL
	}
	const flags = syscall.O_DIRECTORY | syscall.O_NOFOLLOW | syscall.O_CLOEXEC
	root, err := syscall.Open(dir, flags, 0)
	if err != nil {
		return -1, err
	}
	defer syscall.Close(root)
	if !privateKeyDir(root) {
		return -1, syscall.EACCES
	}
	const name = "memosatchel"
	if err := syscall.Mkdirat(root, name, 0700); err != nil && err != syscall.EEXIST {
		return -1, err
	}
	fd, err := syscall.Openat(root, name, flags, 0)
	if err != nil {
		return -1, err
	}
	if !privateKeyDir(fd) || syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		syscall.Close(fd)
		return -1, syscall.EACCES
	}
	return fd, nil
}

func privateKeyDir(fd int) bool {
	var stat syscall.Stat_t
	return syscall.Fstat(fd, &stat) == nil && stat.Uid == uint32(os.Geteuid()) && stat.Mode&0777 == 0700
}
