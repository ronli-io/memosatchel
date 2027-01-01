package app

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func scanFile(rev int, text string) []byte {
	return fmt.Appendf(nil, "MemoSatchel-notes-v1\nitem1\t%d\t2025-01-03T00:00:00Z\tfact\t%s\n", rev, text)
}

func TestRescanAtomic(t *testing.T) {
	v := localVault(t, true)
	plan := func(data []byte) NotesPreview {
		t.Helper()
		p, e := v.PreviewNotes("Inventory", "Notebook", data)
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	status := func(want int) {
		t.Helper()
		c, e := v.NotesStatus("Inventory", "Notebook")
		if e != nil || c.Generation != want {
			t.Fatalf("expected checkpoint %d", want)
		}
	}
	status(0)
	first := []byte(noteFixture)
	if e := v.CommitNotes(plan(first), first); e != nil {
		t.Fatal(e)
	}
	status(1)
	var id string
	if e := v.db.QueryRow("select id from revisions where body='privatecanary'").Scan(&id); e != nil {
		t.Fatal(e)
	}
	if v.AddConnection("Reader", "Inventory", "read", 0) != nil || v.Share(id, 1, "Reader", "visible", 0, false) != nil {
		t.Fatal("grant")
	}
	next := scanFile(2, "newcanary")
	p := plan(next)
	if p.Update != 1 || p.Missing != 1 || p.Generation != 1 {
		t.Fatal("expected update and absent item")
	}
	if plan(scanFile(3, "gap")).Gaps != 1 {
		t.Fatal("gap not detected")
	}
	if _, e := v.db.Exec("create trigger fail_checkpoint before update on note_checkpoints begin select raise(abort,'fixture'); end"); e != nil {
		t.Fatal(e)
	}
	if v.CommitNotes(p, next) == nil {
		t.Fatal("checkpoint failure ignored")
	}
	status(1)
	if b, e := v.BriefFor("Reader", "visible", nil, nil); e != nil || len(b) == 0 {
		t.Fatal("rolled back grant lost")
	}
	if _, e := v.db.Exec("drop trigger fail_checkpoint"); e != nil {
		t.Fatal(e)
	}
	if e := v.CommitNotes(p, next); e != nil {
		t.Fatal(e)
	}
	status(2)
	if v.CommitNotes(p, next) != domain.ErrConflict || plan(next).Duplicates != 1 || plan(first).Stale != 1 {
		t.Fatal("replay")
	}
	if b, e := v.BriefFor("Reader", "visible", nil, nil); e != nil || len(b) > 0 {
		t.Fatal("old grant visible")
	}
	if info, e := v.Inspect(id); e != nil || !strings.Contains(info, "newcanary") || !strings.Contains(info, "current=2") {
		t.Fatal("missing revision")
	}
	third := scanFile(3, "third")
	stale := plan(third)
	if v.Correct(id, 2, "owner correction") != nil || v.CommitNotes(stale, third) != domain.ErrConflict || plan(third).Conflicts != 1 {
		t.Fatal("overwrote owner")
	}
	if v.Delete(id, 3) != nil || plan(third).Suppressed != 1 {
		t.Fatal("resurrection")
	}
	status(2)
	if s, e := v.NotesStatus("Inventory", "Other"); e != nil || s.Generation != 0 {
		t.Fatal("cross-source checkpoint")
	}
	if e := v.ForgetSuppression("Inventory", "Notebook", "item2"); e != domain.ErrDenied {
		t.Fatal("live marker removed")
	}
	if e := v.ForgetSuppression("Inventory", "Notebook", "item1"); e != nil || plan(third).New != 1 {
		t.Fatal("explicit reset")
	}
}

func TestRescanUpgrade(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	key := make([]byte, 32)
	rand.Read(key)
	v := New(dir)
	if v.CreateEmpty(key) != nil {
		t.Fatal("fixture")
	}
	defer v.Lock()
	data := []byte(noteFixture)
	p, e := v.PreviewNotes("Inventory", "Notebook", data)
	if e != nil || v.CommitNotes(p, data) != nil {
		t.Fatal("seed")
	}
	// Reconstruct the exact schema 4 mapping with no stream or local revision.
	_, e = v.db.Exec(`drop table note_decisions; drop table archive_links; drop table archives; drop table unsupported; drop table note_checkpoints; drop index note_stream;
 alter table note_sources drop column stream;
 alter table note_sources drop column local_rev;
 pragma user_version=4;`)
	if e != nil {
		t.Fatal(e)
	}
	unlock := func() {
		v.Lock()
		if e := v.Unlock(key, false); e != nil {
			t.Fatal(e)
		}
	}
	unlock()
	newer := append(scanFile(2, "revision"), []byte("item3\t5\t2025-01-02T00:00:00Z\tfact\tnew\ninvalid\n")...)
	p, e = v.PreviewNotes("Inventory", "Notebook", newer)
	if e != nil || p.New != 1 || p.Update != 1 || p.Generation != 0 || p.Rejected != 1 {
		t.Fatal("upgrade preview")
	}
	if e = v.CommitNotes(p, newer); e != nil {
		t.Fatal(e)
	}
	unlock()
	s, e := v.NotesStatus("Inventory", "Notebook")
	if e != nil || s.Generation != 1 || s.Added != 1 || s.Updated != 1 || s.Skipped != 1 {
		t.Fatal("lost checkpoint")
	}
	if p, e = v.PreviewNotes("Inventory", "Notebook", newer); e != nil || p.Duplicates != 2 || p.Missing != 0 {
		t.Fatal("replay after restart")
	}
	if p, e = v.PreviewNotes("Inventory", "Notebook", data); e != nil || p.Duplicates != 1 || p.Stale != 1 || p.Missing != 1 {
		t.Fatal("old rows")
	}
}

func BenchmarkRescan500(b *testing.B)      { benchmarkRescan(b, false) }
func BenchmarkReviewNotes500(b *testing.B) { benchmarkRescan(b, true) }
func benchmarkRescan(b *testing.B, review bool) {
	dir := b.TempDir()
	if os.Chmod(dir, 0700) != nil {
		b.Fatal("permissions")
	}
	key := make([]byte, 32)
	rand.Read(key)
	v := New(dir)
	if v.CreateEmpty(key) != nil || v.AddConnection("Reader", "Inventory", "read", 0) != nil {
		b.Fatal("fixture")
	}
	defer v.Lock()
	batch := func(rev int) []byte {
		var buf bytes.Buffer
		buf.WriteString("MemoSatchel-notes-v1\n")
		for i := range 500 {
			fmt.Fprintf(&buf, "item%d\t%d\t2025-01-02T00:00:00Z\tfact\trevision %d\n", i, rev, rev)
		}
		return buf.Bytes()
	}
	data := batch(1)
	p, e := v.PreviewNotes("Inventory", "Notebook", data)
	if e != nil || v.CommitNotes(p, data) != nil {
		b.Fatal("seed")
	}
	if review {
		conflicts := bytes.ReplaceAll(data, []byte("revision 1"), []byte("alternative"))
		b.ResetTimer()
		for range b.N {
			p, rows, e := v.ReviewNotes("Inventory", "Notebook", conflicts)
			if e != nil || p.Conflicts != 500 || len(rows) != 20 {
				b.Fatal("review")
			}
		}
		return
	}
	rev := 1
	for b.Loop() {
		rev++
		data = batch(rev)
		p, e = v.PreviewNotes("Inventory", "Notebook", data)
		if e != nil || p.Update != 500 || v.CommitNotes(p, data) != nil {
			b.Fatal("update")
		}
	}
}
