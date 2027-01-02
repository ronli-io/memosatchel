package main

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

func TestDesktopSession(t *testing.T) {
	s := &session{}
	defer s.close()
	for _, op := range []string{"list", "add", "approve", "share", "view", "inbox", "revoke", "delete", "activity", "unknown"} {
		if _, err := s.run(request{Op: op}); err == nil {
			t.Fatalf("%s while locked", op)
		}
	}
	do := func(r request) reply {
		t.Helper()
		v, e := s.run(r)
		if e != nil {
			t.Fatalf("%s: %v", r.Op, e)
		}
		return v
	}
	do(request{Op: "demo"})
	dir := s.dir
	if _, e := s.run(request{Op: "pair", To: "Builder"}); e != domain.ErrDenied {
		t.Fatal("practice pairing")
	}
	if _, e := s.run(request{Op: "create"}); e == nil {
		t.Fatal("second session")
	}
	page := do(request{Op: "list"}).Page
	if len(page.Records) != 1 || len(page.Records[0].Recipients) != 0 {
		t.Fatal("initial privacy")
	}
	r := page.Records[0]
	inbox := do(request{Op: "inbox"}).Inbox
	if len(inbox) != 1 {
		t.Fatal("demo inbox")
	}
	do(request{Op: "approve", ID: inbox[0].ID, To: "Builder", Text: "untrusted"})
	if len(do(request{Op: "inbox"}).Inbox) != 0 {
		t.Fatal("pending")
	}
	if _, e := s.run(request{Op: "share", ID: r.ID, Rev: r.Rev, To: "Builder"}); e == nil {
		t.Fatal("empty outbound text")
	}
	do(request{Op: "share", ID: r.ID, Rev: r.Rev, To: "Builder", Text: "atomic transfer"})
	view := do(request{Op: "view", To: "Builder", Text: "atomic"}).Text
	if !strings.Contains(view, "atomic transfer") || strings.Contains(view, "pricing") {
		t.Fatal("disclosure")
	}
	do(request{Op: "edit", ID: r.ID, Rev: r.Rev, Text: "new version"})
	if do(request{Op: "view", To: "Builder", Text: "atomic"}).Text != "" {
		t.Fatal("stale sharing")
	}
	if _, e := s.run(request{Op: "delete", ID: r.ID, Rev: r.Rev}); e == nil {
		t.Fatal("stale delete")
	}
	do(request{Op: "delete", ID: r.ID, Rev: r.Rev + 1})
	do(request{Op: "revoke", To: "Builder"})
	if _, e := s.run(request{Op: "view", To: "Builder", Text: "atomic"}); e == nil {
		t.Fatal("revoked")
	}
	do(request{Op: "lock"})
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("demo cleanup")
	}
	if _, e := s.run(request{Op: "list"}); e == nil {
		t.Fatal("unlocked")
	}
}

func TestSavedDesktop(t *testing.T) {
	dir, err := os.MkdirTemp("/tmp", "msd-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	v := app.New(dir)
	if err = v.CreateEmpty(key); err != nil {
		t.Fatal(err)
	}
	v.Lock()
	if err = os.WriteFile(filepath.Join(dir, "vault.id"), []byte("Test"), 0600); err != nil {
		t.Fatal(err)
	}
	load := func(account string) ([]byte, error) {
		if account != "Test" {
			t.Fatal("bad identifier")
		}
		return bytes.Clone(key), nil
	}
	s := session{dir: dir}
	defer s.close()
	if err = s.attach(load); err != nil {
		t.Fatal(err)
	}
	for _, r := range []request{
		{Op: "space", Space: "Project"},
		{Op: "add", Space: "Project", Text: "private pricing"},
		{Op: "connect", To: "Reader", Space: "Project", Scope: "read"},
	} {
		if _, err = s.run(r); err != nil {
			t.Fatal(r.Op, err)
		}
	}
	page, err := s.run(request{Op: "list"})
	if err != nil || len(page.Page.Records) != 1 || page.Text != dir {
		t.Fatal("missing saved page")
	}
	id := page.Page.Records[0].ID
	r := request{Op: "share", ID: id, Rev: 1, To: "Reader"}
	for _, r.Text = range []string{"rate\u202e123", "hide\u200btext", "two\nlines", "\u2066word"} {
		if _, err = s.run(r); err == nil {
			t.Fatal("unsafe preview")
		}
	}
	r.Text = "transfer together"
	if _, err = s.run(r); err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	bridge, read, write, err := app.Connect(ctx, dir, "Reader")
	if err != nil || !read || write {
		t.Fatal("unexpected rights")
	}
	query := domain.Recall{Query: "transfer"}
	result, err := bridge.Recall(ctx, query)
	if err != nil || len(result.Items) != 1 || result.Items[0].Text != r.Text {
		t.Fatal("unexpected wording")
	}
	if err = s.close(); err != nil {
		t.Fatal(err)
	}
	if _, err = bridge.Recall(ctx, query); err == nil {
		t.Fatal("read after lock")
	}
	s.dir = dir
	if err = s.attach(load); err != nil {
		t.Fatal(err)
	}
	if _, err = s.run(request{Op: "withdraw", ID: id, To: "Reader"}); err != nil {
		t.Fatal(err)
	}
	result, err = bridge.Recall(ctx, query)
	if err != nil || len(result.Items) != 0 {
		t.Fatal("withdraw after restart")
	}
}
