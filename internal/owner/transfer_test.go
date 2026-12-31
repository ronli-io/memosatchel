package owner

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func testConsole(t *testing.T) *console {
	t.Helper()
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	v := app.New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if err := v.Unlock(key, true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Lock)
	return &console{dir: dir, vault: v}
}

func TestStage(t *testing.T) {
	c := testConsole(t)
	a, _ := os.ReadFile(filepath.Join(c.dir, "A.token"))
	for _, s := range []string{"red", "blue"} {
		r, e := c.vault.Propose(string(a), domain.Proposal{Kind: "decision", Text: "private" + s, IdempotencyKey: s})
		if e != nil {
			t.Fatal(e)
		}
		line := "stage " + r.ProposalID + " B 0 public" + s
		out, e := c.command(line)
		if e != nil || !strings.Contains(out, "private"+s) || !strings.Contains(out, "public"+s) {
			t.Fatal("stage")
		}
		if _, e = c.command("amend " + r.ProposalID + " altered"); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := c.command("approve-batch"); e != nil {
		t.Fatal(e)
	}
	if _, e := c.command("approve-batch"); e == nil {
		t.Fatal("replay")
	}
	if _, e := c.command("view B publicred"); e != nil || !bytes.Contains(c.preview, []byte("publicred")) {
		t.Fatal("missing share")
	}
}

func TestFileCommands(t *testing.T) {
	c := testConsole(t)
	if _, e := c.command("add Personal fact - 0 syntheticmarker"); e != nil {
		t.Fatal(e)
	}
	backup := filepath.Join(t.TempDir(), "test.age")
	key := filepath.Join(t.TempDir(), "test.agekey")
	file := filepath.Join(t.TempDir(), "test.memosatchel.json")
	if _, e := c.command("export " + file); e == nil {
		t.Fatal("no warning")
	}
	for _, line := range []string{"backup " + backup + " " + key, "export PLAINTEXT " + file} {
		if _, e := c.command(line); e != nil {
			t.Fatal(e)
		}
		if _, e := c.command(line); e == nil {
			t.Fatal("overwrote")
		}
	}
	for _, path := range []string{backup, key, file} {
		info, e := os.Stat(path)
		if e != nil || info.Mode().Perm() != 0600 {
			t.Fatal("unsafe mode")
		}
		data, _ := os.ReadFile(path)
		if bytes.Contains(data, []byte("syntheticmarker")) != (path == file) {
			t.Fatal("unexpected plaintext")
		}
	}
}
