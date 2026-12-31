package app

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/storage"
)

const noteFixture = "MemoSatchel-notes-v1\nitem1\t1\t2025-01-02T00:00:00Z\tfact\tprivatecanary\ninvalid\nitem2\t1\t2024-01-01T00:00:00Z\tdecision\tprivateother\n"

func TestNotesPrivate(t *testing.T) {
	v := localVault(t, true)
	data := []byte(noteFixture)
	preview := func() NotesPreview {
		t.Helper()
		p, e := v.PreviewNotes("Inventory", "Notebook", data)
		if e != nil {
			t.Fatal(e)
		}
		return p
	}
	count := func(want int) {
		t.Helper()
		var n int
		if v.db.QueryRow("select count(*) from records").Scan(&n) != nil || n != want {
			t.Fatal("record count")
		}
	}
	p := preview()
	if p.New != 2 || p.Rejected != 1 || p.First != "2024-01-01T00:00:00Z" || p.Last != "2025-01-02T00:00:00Z" {
		t.Fatal("preview")
	}
	count(0)
	if v.CommitNotes(p, append(data, 'x')) == nil {
		t.Fatal("substituted file")
	}
	count(0)
	if _, e := v.db.Exec("create trigger fail_note before insert on records when (select count(*) from records)>0 begin select raise(abort,'synthetic'); end"); e != nil {
		t.Fatal(e)
	}
	if v.CommitNotes(p, data) == nil {
		t.Fatal("partial batch")
	}
	count(0)
	if _, e := v.db.Exec("drop trigger fail_note"); e != nil {
		t.Fatal(e)
	}
	if e := v.CommitNotes(p, data); e != nil {
		t.Fatal(e)
	}
	count(2)
	if v.CommitNotes(p, data) == nil {
		t.Fatal("stale preview")
	}
	if again := preview(); again.New != 0 || again.Duplicates != 2 {
		t.Fatal("duplicate import")
	}
	if v.AddConnection("Reader", "Inventory", "read", 0) != nil {
		t.Fatal("reader")
	}
	if b, e := v.BriefFor("Reader", "privatecanary", nil, nil); e != nil || len(b) != 0 {
		t.Fatal("unexpected grant")
	}
	var id string
	if v.db.QueryRow("select id from revisions where updated='2025-01-02T00:00:00Z' and source='historical'").Scan(&id) != nil {
		t.Fatal("source metadata")
	}
	if e := v.Correct(id, 1, "owner revision"); e != nil {
		t.Fatal(e)
	}
	changed := bytes.Replace(data, []byte("privatecanary"), []byte("changed"), 1)
	if diff, e := v.PreviewNotes("Inventory", "Notebook", changed); e != nil || diff.Conflicts != 1 || diff.New != 0 {
		t.Fatal("conflict")
	}
	if export, e := v.Export(); e != nil || !bytes.Contains(export, []byte("historical")) || localVault(t, true).Import(export) != nil {
		t.Fatal("recovery")
	}
	if v.Delete(id, 2) != nil || preview().Suppressed != 1 {
		t.Fatal("deletion suppression")
	}
	if events, e := v.Activity(); e != nil || strings.Contains(events, "privatecanary") || strings.Contains(events, "item1") {
		t.Fatal("activity")
	}
	count(1)
}

func BenchmarkNotes500(b *testing.B) {
	var buf bytes.Buffer
	buf.WriteString("MemoSatchel-notes-v1\n")
	for i := range 500 {
		fmt.Fprintf(&buf, "item%d\t1\t2025-01-02T00:00:00Z\tfact\tsynthetic note\n", i)
	}
	dir := b.TempDir()
	if os.Chmod(dir, 0700) != nil {
		b.Fatal("permissions")
	}
	key := make([]byte, 32)
	rand.Read(key)
	v := New(dir)
	if v.CreateEmpty(key) != nil {
		b.Fatal("fixture")
	}
	defer v.Lock()
	i := 0
	for b.Loop() {
		i++
		preview, e := v.PreviewNotes("Inventory", fmt.Sprintf("Book%d", i), buf.Bytes())
		if e != nil || preview.New != 500 || v.CommitNotes(preview, buf.Bytes()) != nil {
			b.Fatal("batch")
		}
	}
}

func TestNotesUpgrade(t *testing.T) {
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
	_, e = db.Exec(storage.Schema + storage.Alpha + `alter table connections add column paused integer not null default 0;
 insert into connections(id,space,token,reader,writer,auto) values('Planner','Inventory','synthetic',1,1,1);
 pragma user_version=3;`)
	db.Close()
	if e != nil {
		t.Fatal(e)
	}
	v := New(dir)
	defer v.Lock()
	unlock := func() {
		if e := v.Unlock(key, false); e != nil {
			t.Fatal(e)
		}
		if h, e := v.Home(); e != nil || !strings.Contains(h, "capture=automatic") {
			t.Fatal("changed consent")
		}
	}
	unlock()
	data := []byte(noteFixture)
	p, e := v.PreviewNotes("Inventory", "Notebook", data)
	if e != nil {
		t.Fatal(e)
	}
	v.Lock()
	unlock()
	if v.CommitNotes(p, data) == nil {
		t.Fatal("stale session")
	}
	p, e = v.PreviewNotes("Inventory", "Notebook", data)
	if e != nil || v.CommitNotes(p, data) != nil {
		t.Fatal("import")
	}
	v.Lock()
	unlock()
	p, e = v.PreviewNotes("Inventory", "Notebook", data)
	if e != nil || p.Duplicates != 2 || p.New != 0 {
		t.Fatal("restart duplicates")
	}
}
