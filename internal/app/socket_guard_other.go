//go:build !darwin && !linux

package app

import (
	"errors"
	"os"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Without the directory lock, never reclaim an existing socket path.
func reserveSocket(_, path string, _ os.FileInfo) (func(), error) {
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		return nil, domain.ErrDenied
	}
	return func() {}, nil
}
