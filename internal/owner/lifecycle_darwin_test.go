//go:build darwin && cgo

package owner

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestLocalInstallation(t *testing.T) {
	if os.Getenv("MEMOSATCHEL_TEST_KEYCHAIN") != "1" {
		t.Skip("requires temporary Keychain item")
	}
	dir := filepath.Join(t.TempDir(), "synthetic")
	if e := Init(dir); e != nil {
		t.Fatal(e)
	}
	account, e := os.ReadFile(filepath.Join(dir, "vault.id"))
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if DeleteKey(string(account)) != nil {
			t.Error("temporary item cleanup failed")
		}
	}()
	for range 2 {
		c := console{vault: app.New(dir), dir: dir}
		if _, e := c.command("inbox"); e != domain.ErrLocked {
			t.Fatal("default unlocked")
		}
		if _, e := c.command("unlock"); e != nil {
			t.Fatal(e)
		}
		if _, e := c.command("inbox"); e != nil {
			t.Fatal(e)
		}
		if _, e := c.command("lock"); e != nil {
			t.Fatal(e)
		}
	}
}

func TestKeychainRecovery(t *testing.T) {
	if os.Getenv("MEMOSATCHEL_TEST_KEYCHAIN") != "1" {
		t.Skip("requires isolated Keychain items")
	}
	src := testConsole(t)
	if _, e := src.command("add Personal preference theme 0 use green"); e != nil {
		t.Fatal(e)
	}
	backup := filepath.Join(t.TempDir(), "copy.age")
	key := filepath.Join(t.TempDir(), "identity.agekey")
	plain := filepath.Join(t.TempDir(), "copy.memosatchel.json")
	for _, line := range []string{"backup " + backup + " " + key, "export PLAINTEXT " + plain} {
		if _, e := src.command(line); e != nil {
			t.Fatal(e)
		}
	}
	original, e := src.vault.Export()
	if e != nil {
		t.Fatal(e)
	}
	src.vault.Lock()
	for _, mode := range []string{"restore", "import"} {
		t.Run(mode, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "fresh")
			var err error
			if mode == "restore" {
				err = Recover(dir, backup, key)
			} else {
				err = ImportPlaintext(dir, plain)
			}
			if err != nil {
				t.Fatal(err)
			}
			account, e := os.ReadFile(filepath.Join(dir, "vault.id"))
			if e != nil {
				t.Fatal(e)
			}
			defer func() {
				if DeleteKey(string(account)) != nil {
					t.Error("cleanup failed")
				}
			}()
			dst := console{dir: dir, vault: app.New(dir)}
			defer dst.vault.Lock()
			if _, e = dst.command("unlock"); e != nil {
				t.Fatal(e)
			}
			data, e := dst.vault.Export()
			if e != nil || !bytes.Equal(original, data) {
				t.Fatal("changed history")
			}
			if paths, e := filepath.Glob(filepath.Join(dir, "*.token")); e != nil || len(paths) != 0 {
				t.Fatal("existing access")
			}
			if _, e = dst.command("connect NewReader Personal read 0"); e != nil {
				t.Fatal(e)
			}
			if _, e = dst.command("view NewReader green"); e != nil || len(dst.preview) > 0 {
				t.Fatal("unapproved access")
			}
		})
	}
}
