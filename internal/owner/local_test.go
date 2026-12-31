package owner

import (
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestLocalCommands(t *testing.T) {
	dir := t.TempDir()
	if e := os.Chmod(dir, 0700); e != nil {
		t.Fatal(e)
	}
	v := app.New(dir)
	c := console{vault: v, dir: dir}
	call := func(line string) string {
		t.Helper()
		out, e := c.command(line)
		if e != nil {
			t.Fatal(strings.Fields(line)[0], e)
		}
		return out
	}
	if call("home") != "Locked" {
		t.Fatal("missing lock status")
	}
	key := make([]byte, 32)
	rand.Read(key)
	if e := v.Unlock(key, true); e != nil {
		t.Fatal(e)
	}
	defer v.Lock()
	for _, line := range []string{"space Bad!", "connect Planner Billing read 0", "connect Planner Inventory both -1", "auto A yes", "grant ID 0 B 0 false - x", "delete ID -2", "view ../B test", "add Inventory fact key nonsense private", "add Inventory fact key 0 x\n"} {
		if _, e := c.command(line); e == nil {
			t.Fatal("malformed command accepted")
		}
	}
	call("space Billing")
	call("connect Planner Billing both 0")
	if !strings.Contains(call("test Planner"), "Billing both") {
		t.Fatal("scope")
	}
	record := call("add Billing decision price 0 PrivateCanary")
	if _, e := c.command("add Billing decision price 0 alternative"); e != domain.ErrConflict {
		t.Fatal("duplicate fact key")
	}
	if home := call("home"); !strings.Contains(home, "Billing") || !strings.Contains(home, "Planner") || !strings.Contains(home, record) || strings.Contains(home, "PrivateCanary") {
		t.Fatal("home state")
	}
	call("grant " + record + " 1 Planner 0 true warehouse,transfer Approved text")
	if output := call("view Planner transfer"); !strings.Contains(output, "Approved text") || strings.Contains(output, "PrivateCanary") || c.recipient != "Planner" || len(c.preview) == 0 {
		t.Fatal("preview mismatch")
	}
	call("unshare " + record + " Planner")
	if _, e := v.BriefFor("Planner", "transfer", c.preview, io.Discard); e != domain.ErrConflict {
		t.Fatal("outdated copy")
	}
	if history := call("inspect " + record); !strings.Contains(history, "PrivateCanary") || !strings.Contains(history, "Approved text") {
		t.Fatal("version history")
	}
	token, e := os.ReadFile(filepath.Join(dir, "Planner.token"))
	if e != nil {
		t.Fatal(e)
	}
	r, e := v.Propose(string(token), domain.Proposal{Text: "new", Kind: "decision", IdempotencyKey: "fresh"})
	if e != nil {
		t.Fatal(e)
	}
	call("reject " + r.ProposalID)
	call("auto Planner on")
	call("auto Planner off")
	call("revoke Planner")
	if _, e := c.command("view Planner transfer"); e == nil || len(c.preview) != 0 {
		t.Fatal("revoked preview")
	}
	call("delete " + record + " 1")
	if _, e := c.command("inspect " + record); e == nil {
		t.Fatal("deleted history exposed")
	}
}
