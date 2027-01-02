package owner

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

type lateSyncFailure struct{ transferFile }

func (lateSyncFailure) Sync() error { return syscall.EIO }

func TestTransferRetry(t *testing.T) {
	c := testConsole(t)
	if _, err := c.command("add Inventory decision - 0 synthetic retry marker"); err != nil {
		t.Fatal("fixture creation")
	}
	dir, keys := t.TempDir(), t.TempDir()
	create := func(path string) (transferFile, error) {
		f, err := createTransferFile(path)
		if err != nil || strings.HasSuffix(path, ".agekey") {
			return f, err
		}
		return lateSyncFailure{f}, nil
	}
	plain := filepath.Join(dir, "failed.memosatchel.json")
	msg, err := c.saveWith([]string{"export", "PLAINTEXT", plain}, create)
	if msg != "" || err == nil || commandFailure(err) != "Denied or unavailable. Check lock, command and revision." {
		t.Fatal("backup diagnostic escaped to export")
	}
	if _, err := os.Lstat(plain); !os.IsNotExist(err) {
		t.Fatal("failed plaintext output left behind")
	}

	failedKey := filepath.Join(keys, "first.agekey")
	msg, err = c.saveWith([]string{"backup", filepath.Join(dir, "first.age"), failedKey}, create)
	if msg != "" || err == nil || !strings.Contains(commandFailure(backupFailure(err)), "Backup could not be finalized") {
		t.Fatal("missing finalization warning")
	}
	archive, identity := filepath.Join(dir, "retry.age"), filepath.Join(keys, "retry.agekey")
	if _, err := c.command("backup " + archive + " " + identity); err != nil {
		t.Fatal("backup retry")
	}
	input, err := os.Open(archive)
	if err != nil {
		t.Fatal("retry archive unavailable")
	}
	defer input.Close()
	material, err := os.ReadFile(identity)
	defer clear(material)
	if err != nil {
		t.Fatal("retry identity unavailable")
	}
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	destination := t.TempDir()
	if os.Chmod(destination, 0700) != nil {
		t.Fatal("private destination")
	}
	dst := app.New(destination)
	defer dst.Lock()
	if dst.CreateEmpty(key) != nil {
		t.Fatal("retry destination creation")
	}
	if dst.Restore(input, material) != nil {
		t.Fatal("retry restore")
	}
	original, err := c.vault.Export()
	defer clear(original)
	restored, restoreErr := dst.Export()
	defer clear(restored)
	if err != nil || restoreErr != nil || !bytes.Equal(original, restored) {
		t.Fatal("retry lost private history")
	}
}
