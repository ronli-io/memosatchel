package owner

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestIngest(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	path := filepath.Join(dir, "test notes.msnotes")
	const data = "MemoSatchel-notes-v1\nitem1\t1\t2025-01-02T00:00:00Z\tfact\tprivatecanary\ninvalid\n"
	if os.WriteFile(path, []byte(data), 0600) != nil {
		t.Fatal("file")
	}
	v := app.New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if v.CreateEmpty(key) != nil {
		t.Fatal("vault")
	}
	defer v.Lock()
	c := console{vault: v}
	preview := "ingest Inventory Notebook " + path
	run := func(line, want string) {
		t.Helper()
		out, e := c.command(line)
		if strings.Contains(out, "privatecanary") || strings.Contains(out, "item1") || strings.Contains(out, path) || (e != nil) != (want == "") || !strings.Contains(out, want) {
			t.Fatalf("unexpected outcome for %s", strings.Fields(line)[0])
		}
	}
	run("ingest-confirm", "")
	run(preview, "rejected=1")
	run("ingest-cancel", "Cancelled")
	run("ingest-confirm", "")
	run(preview, "archive=off")
	run("home", "Unlocked")
	run("ingest-confirm", "")
	run(preview, "estimate")
	if os.WriteFile(path, []byte(data+"another\n"), 0600) != nil {
		t.Fatal("change")
	}
	run("ingest-confirm", "")
	run(preview, "new=1")
	run("ingest-confirm", "Imported 1")
	run(preview, "duplicates=1")
	run("ingest-confirm", "")
	if os.Chmod(path, 0644) != nil {
		t.Fatal("chmod")
	}
	run(preview, "")
	if os.Chmod(path, 0600) != nil || os.Symlink(path, path+".msnotes") != nil {
		t.Fatal("symlink")
	}
	run(preview+".msnotes", "")
	run("lock", "Locked")
	run(preview, "")
}
