package app

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestLifecycle(t *testing.T) {
	dir := t.TempDir()
	key := make([]byte, 32)
	rand.Read(key)
	v := New(dir)
	now := int64(100)
	v.clock = func() time.Time { return time.Unix(now, 0) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.Chmod(dir, 0700))
	must(v.Unlock(key, true))
	defer v.Lock()
	token := func(id string) string {
		b, e := os.ReadFile(filepath.Join(dir, id+".token"))
		must(e)
		return string(b)
	}
	a, b := token("A"), token("B")
	p := domain.Proposal{Text: "atomic transfer privatepricing", Kind: "decision", IdempotencyKey: "p"}
	for _, bad := range []string{"", b, "fake"} {
		if _, e := v.Propose(bad, p); e != domain.ErrDenied {
			t.Fatal("proposal authorized")
		}
	}
	r, e := v.Propose(a, p)
	must(e)
	retry, e := v.Propose(a, p)
	must(e)
	if retry != r {
		t.Fatal("retry")
	}
	p.Text = "other"
	if _, e = v.Propose(a, p); e != domain.ErrConflict {
		t.Fatal("collision")
	}
	check := func(q string, want int) {
		t.Helper()
		res, e := v.Recall(b, domain.Recall{Query: q})
		must(e)
		if len(res.Items) != want || res.Truncated {
			t.Fatal("unexpected visibility")
		}
	}
	check("atomic", 0)
	id, e := v.Approve(r.ProposalID, "B", "atomic transfer", 0, true)
	must(e)
	p.Text = "atomic transfer privatepricing"
	if replay, err := v.Propose(a, p); err != nil || replay != r {
		t.Error("retry revealed decision")
	}
	check("atomic", 1)
	check("privatepricing", 0)
	if _, e = v.Recall(a, domain.Recall{Query: "atomic"}); e != domain.ErrDenied {
		t.Fatal("wrong audience")
	}
	v.Lock()
	if _, e = v.Recall(b, domain.Recall{Query: "atomic"}); e != domain.ErrLocked {
		t.Fatal("lock")
	}
	must(v.Unlock(key, false))
	check("atomic", 1)
	must(v.Correct(id, 1, "new privatepricing"))
	if v.Correct(id, 1, "stale") != domain.ErrConflict {
		t.Fatal("stale")
	}
	check("atomic", 0)
	check("new", 0)
	must(v.Share(id, 2, "B", "new wording", 101, false))
	_, e = v.db.Exec("insert into ftsB values(?,?,'')", id, "obsolete")
	must(e)
	check("obsolete", 0)
	check("new", 1)
	preview, e := v.Brief(b, "new", nil, nil)
	must(e)
	var clipboard bytes.Buffer
	_, e = v.Brief(b, "new", preview, &clipboard)
	must(e)
	if !bytes.Equal(preview, clipboard.Bytes()) || !bytes.Contains(preview, []byte("new wording")) {
		t.Fatal("copy")
	}
	now++
	check("new", 0)
	if _, e = v.Brief(b, "new", preview, &clipboard); e == nil {
		t.Fatal("stale copy")
	}
	must(v.Share(id, 2, "B", "new wording", 0, false))
	must(v.Revoke("B"))
	if _, e = v.Brief(b, "new", nil, nil); e != domain.ErrDenied {
		t.Fatal("revoked brief")
	}
	if _, e = v.Recall(b, domain.Recall{Query: "new"}); e != domain.ErrDenied {
		t.Fatal("revoked read")
	}
}

func TestOtherProjectAndAudit(t *testing.T) {
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	v := New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if e := v.Unlock(key, true); e != nil {
		t.Fatal(e)
	}
	defer v.Lock()
	const marker = "secretcanary"
	if e := v.write(func(tx *sql.Tx) error { return v.insert(tx, "second", "Other", marker) }); e != nil {
		t.Fatal(e)
	}
	if v.Share("second", 1, "B", marker, 0, false) != domain.ErrDenied {
		t.Fatal("wrong project")
	}
	if e := v.Share("second", 1, "C", marker, 0, false); e != nil {
		t.Fatal(e)
	}
	for _, id := range []string{"B", "C"} {
		token, _ := os.ReadFile(filepath.Join(dir, id+".token"))
		res, e := v.Recall(string(token), domain.Recall{Query: marker})
		if e != nil || res.Truncated || (len(res.Items) == 1) != (id == "C") {
			t.Fatal("visibility")
		}
	}
	log, e := v.Activity()
	if e != nil || strings.Contains(log, marker) || !strings.Contains(log, "second@1") {
		t.Fatal("unsafe or missing audit")
	}
}

func TestRestartAndConcurrentCorrection(t *testing.T) {
	dir := t.TempDir()
	os.Chmod(dir, 0700)
	v := New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if e := v.Unlock(key, true); e != nil {
		t.Fatal(e)
	}
	if e := v.write(func(tx *sql.Tx) error { return v.insert(tx, "first", "Inventory", "original") }); e != nil {
		t.Fatal(e)
	}
	v.Lock()
	restarted := New(dir)
	if _, e := restarted.Activity(); e != domain.ErrLocked {
		t.Fatal("unlocked at restart")
	}
	if e := restarted.Unlock(key, false); e != nil {
		t.Fatal(e)
	}
	defer restarted.Lock()
	results := make(chan error, 2)
	for _, s := range []string{"first edit", "second edit"} {
		go func() { results <- restarted.Correct("first", 1, s) }()
	}
	a, b := <-results, <-results
	if !(a == nil && b == domain.ErrConflict || a == domain.ErrConflict && b == nil) {
		t.Fatal("lost update")
	}
}
