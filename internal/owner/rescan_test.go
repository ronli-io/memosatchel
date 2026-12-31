package owner

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestNotesRescan(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	path := filepath.Join(dir, "sync.msnotes")
	v := app.New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if v.CreateEmpty(key) != nil {
		t.Fatal("fixture")
	}
	defer v.Lock()
	c := console{vault: v}
	run := func(cmd, want string) string {
		t.Helper()
		out, err := c.command(cmd)
		if (err != nil) != (want == "") || !strings.Contains(out, want) || strings.Contains(out, "privatecanary") || strings.Contains(out, "itemcanary") {
			t.Fatalf("unexpected %s result", strings.Fields(cmd)[0])
		}
		return out
	}
	const status = "sync-status Inventory Notebook"
	const forget = "forget-suppression Inventory Notebook itemcanary"
	scan := func(rev, want string) {
		t.Helper()
		if os.WriteFile(path, []byte("MemoSatchel-notes-v1\nitemcanary\t"+rev+"\t2026-01-01T00:00:00Z\tfact\tprivatecanary\n"), 0600) != nil {
			t.Fatal("file")
		}
		run("ingest Inventory Notebook "+path, want)
	}
	run(status, "No checkpoint")
	scan("1", "new=1")
	run("ingest-confirm", "Imported 1")
	run(status, "checkpoint=1")
	run(status, "schema 5")
	scan("1", "schema 5")
	scan("3", "gaps=1")
	run("ingest-confirm", "")
	scan("2", "updates=1")
	run("ingest-cancel", "Cancelled")
	run(status, "checkpoint=1")
	scan("2", "clear")
	run("ingest-confirm", "updated 1")
	run(status, "checkpoint=2")
	scan("1", "stale=1")
	scan("2", "duplicates=1")
	home := run("home", "rev=2")
	_, after, _ := strings.Cut(home, "Record \"")
	id, _, _ := strings.Cut(after, " ")
	if id == "" || v.Delete(id, 2) != nil {
		t.Fatal("delete")
	}
	scan("3", "suppressed=1")
	run(forget, "forget-confirm")
	run(status, "checkpoint=2")
	run("forget-confirm", "")
	scan("3", "suppressed=1")
	run(forget, "forget-confirm")
	run("forget-confirm", "Cleared")
	scan("3", "new=1")
	run("lock", "Locked")
	run(status, "")
	run("ingest-confirm", "")
}
