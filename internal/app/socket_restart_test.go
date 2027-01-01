//go:build darwin || linux

package app

import (
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func restartDir(t *testing.T) string {
	t.Helper()
	dir, err := os.MkdirTemp("/tmp", "ms-sock-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	return dir
}

func TestSocketRestart(t *testing.T) {
	for _, kind := range []string{"stale", "active", "regular", "symlink", "directory", "wrong-mode"} {
		t.Run(kind, func(t *testing.T) {
			dir := restartDir(t)
			path := filepath.Join(dir, "vault.sock")
			var err error
			switch kind {
			case "regular":
				err = os.WriteFile(path, []byte("preserve"), 0600)
			case "symlink":
				err = os.Symlink("missing", path)
			case "directory":
				err = os.Mkdir(path, 0700)
			default:
				l, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
				if e != nil {
					t.Fatal(e)
				}
				l.SetUnlinkOnClose(false)
				defer l.Close()
				if kind != "active" {
					l.Close()
				}
				mode := os.FileMode(0600)
				if kind == "wrong-mode" {
					mode = 0666
				}
				err = os.Chmod(path, mode)
			}
			if err != nil {
				t.Fatal(err)
			}
			before, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			stop, err := New(dir).Listen()
			if err == nil {
				defer stop()
			}
			if kind == "stale" {
				if err != nil {
					t.Fatal("stale socket prevented restart")
				}
				return
			}
			after, e := os.Lstat(path)
			if err == nil || e != nil || !os.SameFile(before, after) {
				t.Fatal("occupied path replaced")
			}
			if kind == "active" {
				c, e := net.DialTimeout("unix", path, time.Second)
				if e != nil {
					t.Fatal("existing server disabled")
				}
				c.Close()
			}
		})
	}
}

func TestSingleOwner(t *testing.T) {
	dir := restartDir(t)
	stop, e := New(dir).Listen()
	if e != nil {
		t.Fatal(e)
	}
	defer stop()
	path := filepath.Join(dir, "vault.sock")
	if e = os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if other, err := New(dir).Listen(); err == nil {
		other()
		t.Fatal("second owner acquired active directory")
	}
	if e = os.WriteFile(path, []byte("replacement"), 0600); e != nil {
		t.Fatal(e)
	}
	stop()
	if _, err := os.Lstat(path); err != nil {
		t.Fatal("shutdown removed a replacement file")
	}
}
