package app

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/storage"
)

func TestMigration(t *testing.T) {
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	key := make([]byte, 32)
	rand.Read(key)
	db, e := storage.Open(filepath.Join(dir, "vault.db"), key, true)
	if e != nil {
		t.Fatal(e)
	}
	_, e = db.Exec(storage.Schema + `
 insert into connections(id,token,space,reader,writer) values('B','synthetic','Inventory',1,0);
 create virtual table ftsB using fts5(id UNINDEXED,body);
 insert into records values('old','Inventory',1);
 insert into revisions values('old',1,'password=synthetic','2026-01-01T00:00:00Z');
 insert into grants values('B','old',1,0,0,'visible');
 `)
	db.Close()
	if e != nil {
		t.Fatal(e)
	}
	v := New(dir)
	if e = v.Unlock(key, false); e != nil {
		t.Fatal(e)
	}
	defer v.Lock()
	r, e := v.Recall("synthetic", domain.Recall{Query: "visible"})
	if e != nil || len(r.Items) != 1 {
		t.Fatal("migration", e)
	}
	if e = v.Correct("old", 1, "safe"); e != nil {
		t.Fatal(e)
	}
	if _, e = v.Export(); e == nil {
		t.Fatal("exported unrestorable legacy history")
	}
	if e = v.Delete("old", 2); e != nil {
		t.Fatal(e)
	}
	if _, e = v.Export(); e != nil {
		t.Fatal(e)
	}
}

func TestRecordsAndRemoval(t *testing.T) {
	v := localVault(t, false)
	now := int64(100)
	v.clock = func() time.Time { return time.Unix(now, 0) }
	must := func(e error) {
		t.Helper()
		if e != nil {
			t.Fatal(e)
		}
	}
	b, _ := os.ReadFile(filepath.Join(v.dir, "B.token"))
	a, _ := os.ReadFile(filepath.Join(v.dir, "A.token"))
	id, e := v.AddRecord("Inventory", "preference", "units", "metric", 101)
	must(e)
	if _, e = v.AddRecord("Inventory", "preference", "units", "imperial", 0); e != domain.ErrConflict {
		t.Fatal("duplicate")
	}
	_, e = v.AddRecord("Other", "preference", "units", "imperial", 0)
	must(e)
	must(v.Share(id, 1, "B", "metric", 0, false))
	now++
	r, e := v.Recall(string(b), domain.Recall{Query: "metric"})
	must(e)
	if len(r.Items) > 0 {
		t.Fatal("expired")
	}
	p := domain.Proposal{Kind: "preference", Text: "canary", IdempotencyKey: "a"}
	receipt, e := v.Propose(string(a), p)
	must(e)
	must(v.Reject(receipt.ProposalID))
	if _, e = v.Approve(receipt.ProposalID, "B", "canary", 0, false); e == nil {
		t.Fatal("rejected")
	}
	p.IdempotencyKey = "b"
	receipt, e = v.Propose(string(a), p)
	must(e)
	id, e = v.Approve(receipt.ProposalID, "B", "shown", 0, false)
	must(e)
	must(v.Correct(id, 1, "corrected"))
	must(v.Share(id, 2, "B", "second", 0, false))
	if v.Delete(id, 1) != domain.ErrConflict {
		t.Fatal("stale delete")
	}
	must(v.Delete(id, 2))
	for _, table := range []string{"records", "revisions", "grants", "shares", "ftsB", "proposals"} {
		field := "id"
		if table == "proposals" {
			field = "record_id"
		}
		var n int
		must(v.db.QueryRow("select count(*) from "+table+" where "+field+"=?", id).Scan(&n))
		if n != 0 {
			t.Fatal(table)
		}
	}
	now += 31 * 86400
	log, e := v.Activity()
	must(e)
	if log != "" {
		t.Fatal("retention")
	}
	must(v.Auto("A", true))
	p.Text = "Use metric units."
	p.IdempotencyKey = "c"
	_, e = v.Propose(string(a), p)
	must(e)
	pending, e := v.Inbox()
	must(e)
	if len(pending) != 0 {
		t.Fatal("automatic preference")
	}
	r, e = v.Recall(string(b), domain.Recall{Query: "metric"})
	must(e)
	if len(r.Items) > 0 {
		t.Fatal("automatic disclosure")
	}
}

func TestCaptureRulesAndBatch(t *testing.T) {
	v := localVault(t, false)
	if e := v.Auto("A", true); e != nil {
		t.Fatal(e)
	}
	a, _ := os.ReadFile(filepath.Join(v.dir, "A.token"))
	var ids []string
	for i, tc := range []struct {
		body, nonce string
		bad         bool
	}{
		{"Possibly use dark mode", "one", false}, {"unverified personal claim", "two", false},
		{"password=" + "synthetic", "three", true}, {"hello", "api_key=" + "synthetic", true},
	} {
		r, e := v.Propose(string(a), domain.Proposal{Text: tc.body, IdempotencyKey: tc.nonce, Kind: "preference"})
		if tc.bad {
			if e != domain.ErrInvalid {
				t.Errorf("credential accepted %d", i)
			}
			continue
		}
		if e != nil {
			t.Fatal(e)
		}
		ids = append(ids, r.ProposalID)
	}
	if _, e := v.ApproveBatch([]Decision{{ProposalID: ids[0]}, {ProposalID: ids[1], To: "C", Text: "invalid"}}); e == nil {
		t.Fatal("invalid grant")
	}
	if p, e := v.Inbox(); e != nil || len(p) != 2 {
		t.Fatal("unexpected automatic approval or partial commit")
	}
}

func TestLockDuringRead(t *testing.T) {
	v := localVault(t, false)
	b, _ := os.ReadFile(filepath.Join(v.dir, "B.token"))
	entered, release := make(chan struct{}), make(chan struct{})
	first := true
	v.clock = func() time.Time {
		if first {
			first = false
			close(entered)
			<-release
		}
		return time.Unix(200, 0)
	}
	read := make(chan error, 1)
	go func() { _, e := v.Recall(string(b), domain.Recall{Query: "warehouse"}); read <- e }()
	<-entered
	locked := make(chan struct{})
	go func() { v.Lock(); close(locked) }()
	close(release)
	if e := <-read; e != nil {
		t.Fatal(e)
	}
	<-locked
	if _, e := v.Recall(string(b), domain.Recall{Query: "warehouse"}); e != domain.ErrLocked {
		t.Fatal("read after lock")
	}
}

func TestIndexDeletionMode(t *testing.T) {
	v := localVault(t, false)
	var enabled int
	if v.db.QueryRow("select v from ftsB_config where k='secure-delete'").Scan(&enabled) != nil || enabled != 1 {
		t.Fatal("retained postings")
	}
}
