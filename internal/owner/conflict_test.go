package owner

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestConflictConsole(t *testing.T) {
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
	write := func(body string) {
		if os.WriteFile(path, []byte("MemoSatchel-notes-v1\nitem\t1\t2026-01-01T00:00:00Z\tfact\t"+body+"\n"), 0600) != nil {
			t.Fatal("file")
		}
	}
	write("original")
	run("ingest Inventory Notebook "+path, "new=1")
	run("ingest-confirm", "Imported 1")
	_, after, _ := strings.Cut(run("home", "rev=1"), "Record \"")
	id, _, _ := strings.Cut(after, " ")
	write("alternative")
	review := "review-notes Inventory Notebook " + path
	run("conflicts", "No pending")
	run(review, `"original"`)
	write("replacement")
	run("decide-note 1 accept", "")
	run(review, `"replacement"`)
	run("home", "rev=1")
	run("decide-note 1 reject", "")
	run(review, "decide-note")
	run("decide-note 1 accept", "Recorded")
	run("ingest Inventory Notebook "+path, "resolved=1")
	run("undo "+id+" 2", "undo-confirm")
	run("home", "rev=2")
	run("undo-confirm", "")
	run("undo "+id+" 2", "undo-confirm")
	run("undo-confirm", "private")
	run("home", "rev=3")
	run("undo-confirm", "")
}
