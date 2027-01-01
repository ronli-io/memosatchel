//go:build linux && cgo && libsecret

package owner

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestKeyRuntimeLock(t *testing.T) {
	for _, tc := range []string{"private", "public", "symlink", "shared child", "symlink child", "regular child"} {
		t.Run(tc, func(t *testing.T) {
			root := t.TempDir()
			dir := filepath.Join(root, "runtime")
			child := filepath.Join(dir, "memosatchel")
			if err := os.Mkdir(dir, 0700); err != nil {
				t.Fatal(err)
			}
			var err error
			switch tc {
			case "public":
				err = os.Chmod(dir, 0755)
			case "symlink":
				target := dir
				dir = filepath.Join(root, "link")
				err = os.Symlink(target, dir)
			case "shared child":
				if err = os.Mkdir(child, 0700); err == nil {
					err = os.Chmod(child, 0755)
				}
			case "symlink child":
				err = os.Symlink(dir, child)
			case "regular child":
				err = os.WriteFile(child, nil, 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			fd, err := lockKeyRuntime(dir)
			if err == nil {
				defer syscall.Close(fd)
			}
			if tc != "private" {
				if err == nil {
					t.Fatal("unexpected runtime lock")
				}
				return
			}
			if err != nil {
				t.Fatal("private runtime unavailable")
			}
			if second, err := lockKeyRuntime(dir); err == nil {
				syscall.Close(second)
				t.Fatal("lock not exclusive")
			}
		})
	}
}
