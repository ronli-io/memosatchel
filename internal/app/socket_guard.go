//go:build darwin || linux

package app

import (
	"errors"
	"net"
	"os"
	"syscall"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Hold the directory lock across the socket's lifetime, even if the path
// disappears. A crashed process releases this lock in the kernel.
func reserveSocket(dir, path string, info os.FileInfo) (func(), error) {
	handle, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	release := func() { handle.Close() }
	current, err := handle.Stat()
	if err != nil || !os.SameFile(info, current) || current.Mode().Perm()&0077 != 0 || !ownedByUser(current) ||
		syscall.Flock(int(handle.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		release()
		return nil, domain.ErrDenied
	}
	if err := clearStaleSocket(path); err != nil {
		release()
		return nil, err
	}
	return release, nil
}

func ownedByUser(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Geteuid())
}

func clearStaleSocket(path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || info.Mode().Type() != os.ModeSocket || info.Mode().Perm() != 0600 || !ownedByUser(info) {
		return domain.ErrDenied
	}
	// An older owner may not participate in advisory locking. A timeout or
	// any other ambiguous result must preserve its socket.
	conn, err := net.DialTimeout("unix", path, 250*time.Millisecond)
	if err == nil {
		conn.Close()
		return domain.ErrDenied
	}
	if !errors.Is(err, syscall.ECONNREFUSED) {
		return domain.ErrDenied
	}
	return removeSameSocket(path, info)
}
