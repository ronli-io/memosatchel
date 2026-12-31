//go:build darwin && cgo

package owner

import (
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
