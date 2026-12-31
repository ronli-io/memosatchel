package owner

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestOwnerCommands(t *testing.T) {
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	v := app.New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if e := v.Unlock(key, true); e != nil {
		t.Fatal(e)
	}
	defer v.Lock()
	token, _ := os.ReadFile(filepath.Join(dir, "A.token"))
	r, e := v.Propose(string(token), domain.Proposal{Text: "private", Kind: "fact", IdempotencyKey: "one"})
	if e != nil {
		t.Fatal(e)
	}
	c := console{vault: v, dir: dir}
	for _, line := range []string{"approve", "correct x invalid text", "share x", "unlock", "copy"} {
		if _, e = c.command(line); e == nil {
			t.Fatal("accepted invalid input")
		}
	}
	id, e := c.command("approve " + r.ProposalID + " public")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.command("preview public"); e != nil || len(c.preview) == 0 {
		t.Fatal("preview")
	}
	if _, e = c.command("correct " + id + " 1 changed"); e != nil {
		t.Fatal(e)
	}
	if _, e = c.command("share " + id + " 2 revised"); e != nil {
		t.Fatal(e)
	}
	if _, e = c.command("lock"); e != nil || c.preview != nil {
		t.Fatal("lock")
	}
	if _, e = c.command("inbox"); e != domain.ErrLocked {
		t.Fatal("unlocked")
	}
}
