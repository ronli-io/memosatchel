package owner

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestArchiveCommands(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	key := make([]byte, 32)
	rand.Read(key)
	v := app.New(dir)
	if v.CreateEmpty(key) != nil {
		t.Fatal("fixture")
	}
	defer v.Lock()
	c := console{vault: v}
	path := filepath.Join(dir, "private test.mstranscript")
	const text = "Customer: archivecanary\nAssistant: reply"
	write := func(s string) {
		if os.WriteFile(path, []byte(s), 0600) != nil {
			t.Fatal("input")
		}
	}
	write(text)
	save := fmt.Sprintf("archive Inventory %d %s", time.Now().Unix()+600, path)
	run := func(cmd, want string) string {
		t.Helper()
		out, e := c.command(cmd)
		if (e != nil) != (want == "") || !strings.Contains(out, want) || strings.Contains(out, path) || strings.Contains(out, "archivecanary") && want != "archivecanary" {
			t.Fatalf("unexpected %s result", strings.Fields(cmd)[0])
		}
		return out
	}
	run("archive Inventory 0 "+path, "")
	run(save, "archive-confirm")
	run("archive-cancel", "Cancelled")
	run("archive-confirm", "")
	run(save, "archive-confirm")
	write("changed")
	run("archive-confirm", "")
	run("archives", "No archives")
	write(text)
	run(save, "archive-confirm")
	run("archive-confirm", "Saved")
	id := strings.Fields(run("archives", "Inventory"))[0]
	run("archive-read "+id, "Scrollback")
	run("home", "Unlocked")
	run("archive-confirm", "")
	run("archive-read "+id, "Scrollback")
	if s := run("archive-confirm", "archivecanary"); strings.Contains(s, "\nAssistant") || !strings.Contains(s, `\nAssistant`) {
		t.Fatal("unquoted transcript")
	}
	run("archive-confirm", "")
	record, e := v.AddRecord("Inventory", "fact", "", "private", 0)
	if e != nil {
		t.Fatal(e)
	}
	run("archive-link "+id+" "+record+" 1", "Linked")
	run("archive-remove "+id+" delete", "effect=delete")
	run("archive-cancel", "Cancelled")
	run("archive-remove "+id+" keep", "effect=flag")
	run("archive-confirm", "Removed")
	run("home", "unsupported")
	run("archives", "No archives")
	run(save, "archive-confirm")
	run("lock", "Locked")
	run("archive-confirm", "")
	run(save, "")
}
