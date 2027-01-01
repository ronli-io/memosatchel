package app

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/storage"
)

func TestCaptureMigration(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	key := make([]byte, 32)
	rand.Read(key)
	db, e := storage.Open(filepath.Join(dir, "vault.db"), key, true)
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(storage.Schema + storage.Alpha + `insert into connections(id,space,token,reader,writer,auto) values('Planner','Inventory','synthetic',1,1,1)`)
	db.Close()
	if e != nil {
		t.Fatal(e)
	}
	v := New(dir)
	if e = v.Unlock(key, false); e != nil {
		t.Fatal(e)
	}
	defer v.Lock()
	var version int
	if v.db.QueryRow("pragma user_version").Scan(&version) != nil || version != 7 {
		t.Fatal("expected schema 7")
	}
	if h, e := v.Home(); e != nil || !strings.Contains(h, "capture=manual") {
		t.Fatal("migration must require fresh opt-in")
	}
}

func TestCapturePause(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	v := New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if v.CreateEmpty(key) != nil {
		t.Fatal("fixture")
	}
	defer v.Lock()
	for id, scope := range map[string]string{"Planner": "both", "Writer": "propose", "Reader": "read"} {
		if e := v.AddConnection(id, "Inventory", scope, 0); e != nil {
			t.Fatal(e)
		}
	}
	b, e := v.Bind("Planner")
	if e != nil {
		t.Fatal(e)
	}
	scoped := b.Scoped(true, true, time.Now().Add(time.Minute))
	p := domain.Proposal{Kind: "decision", Text: "pending", IdempotencyKey: "one"}
	r, e := v.Propose(b.token, p)
	if e != nil || v.Auto("Planner", true) != nil {
		t.Fatal("setup")
	}
	id, e := v.AddRecord("Inventory", "decision", "", "private", 0)
	if e != nil || v.Share(id, 1, "Planner", "approved", 0, false) != nil {
		t.Fatal("grant")
	}
	if v.SetPaused("Reader", true) != domain.ErrDenied || v.SetPaused("Unknown", false) != domain.ErrDenied {
		t.Fatal("invalid source")
	}
	if v.SetPaused("Planner", true) != nil || v.Auto("Planner", true) != domain.ErrDenied {
		t.Fatal("pause")
	}
	if _, e := v.Approve(r.ProposalID, "", "", 0, false); e != domain.ErrDenied {
		t.Fatal("approved while paused")
	}
	v.Lock()
	if v.SetPaused("Planner", false) != domain.ErrLocked || v.Unlock(key, false) != nil {
		t.Fatal("restart")
	}
	if h, e := v.Home(); e != nil || !strings.Contains(h, "capture=paused") {
		t.Fatal("lost pause")
	}
	if _, e := v.PreviewRemote("Planner", "both"); e != domain.ErrDenied {
		t.Fatal("stale scope")
	}
	if s := v.dispatch(request{Operation: "scope", ScopeID: "Planner", Token: b.token}); !s.Read || s.Write {
		t.Fatal("bridge scope")
	}
	for _, nonce := range []string{"one", "two"} {
		p.IdempotencyKey = nonce
		if _, e := v.Propose(b.token, p); e != domain.ErrDenied {
			t.Fatal("local write")
		}
		if _, e := scoped.Propose(t.Context(), p); e != domain.ErrDenied {
			t.Fatal("scoped write")
		}
	}
	if got, e := scoped.Recall(t.Context(), domain.Recall{Query: "approved"}); e != nil || len(got.Items) != 1 {
		t.Fatal("lost recall")
	}
	if pending, e := v.Inbox(); e != nil || len(pending) != 1 {
		t.Fatal("unexpected staging")
	}
	writer, e := v.Bind("Writer")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = v.Propose(writer.token, p); e != nil {
		t.Fatal("unrelated writer")
	}
	if v.SetPaused("Planner", false) != nil {
		t.Fatal("resume")
	}
	if _, e = v.Approve(r.ProposalID, "", "", 0, false); e != nil {
		t.Fatal("pending lost")
	}
	p.Kind, p.Text = "preference", "Use metric units."
	if _, e = v.Propose(b.token, p); e != nil {
		t.Fatal("manual proposal")
	}
	if pending, e := v.Inbox(); e != nil || len(pending) != 2 {
		t.Fatal("silent auto resume")
	}
	if v.Revoke("Planner") != nil || v.SetPaused("Planner", false) != domain.ErrDenied {
		t.Fatal("revival")
	}
}
