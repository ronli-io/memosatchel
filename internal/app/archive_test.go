package app

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

const transcript = "Customer: archivecanary\nAssistant: synthetic reply"

func saveArchive(t *testing.T, v *Vault, until int64) string {
	t.Helper()
	p, e := v.PreviewArchive("Inventory", until, []byte(transcript))
	if e != nil {
		t.Fatal(e)
	}
	id, e := v.ConfirmArchive(p, []byte(transcript))
	if e != nil || id == "" {
		t.Fatal("save", e)
	}
	return id
}

func TestArchiveIsolation(t *testing.T) {
	v := localVault(t, false)
	data := []byte(noteFixture)
	notes, e := v.PreviewNotes("Inventory", "Notebook", data)
	if e != nil || v.CommitNotes(notes, data) != nil {
		t.Fatal("notes")
	}
	var n int
	if v.db.QueryRow("select count(*) from archives").Scan(&n) != nil || n != 0 {
		t.Fatal("ordinary import stored an archive")
	}
	now := int64(100)
	v.clock = func() time.Time { return time.Unix(now, 0) }
	p, e := v.PreviewArchive("Inventory", 200, []byte(transcript))
	if e != nil || strings.Contains(p.Summary(), "archivecanary") {
		t.Fatal("preview")
	}
	if _, e = v.ConfirmArchive(p, []byte("substitution")); e == nil {
		t.Fatal("substituted transcript")
	}
	id := saveArchive(t, v, 200)
	if out, e := v.Export(); e != nil || bytes.Contains(out, []byte("archivecanary")) {
		t.Fatal("portable disclosure")
	}
	if out, e := v.BriefFor("B", "archivecanary", nil, nil); e != nil || len(out) != 0 {
		t.Fatal("recall disclosure")
	}
	if out, e := v.Archives(); e != nil || !strings.Contains(out, id) || strings.Contains(out, "archivecanary") {
		t.Fatal("archive listing")
	}
	if _, e = v.Inspect(id); e == nil {
		t.Fatal("ordinary inspection")
	}
	if out, e := v.Activity(); e != nil || strings.Contains(out, "archivecanary") {
		t.Fatal("activity")
	}
	permit, e := v.PlanArchive(id, "read")
	if e != nil || strings.Contains(permit.Summary(), "archivecanary") {
		t.Fatal("authorization")
	}
	copyPermit := *permit
	if out, e := v.ConfirmArchive(permit, nil); e != nil || out != transcript {
		t.Fatal("read")
	}
	if _, e := v.ConfirmArchive(&copyPermit, nil); e == nil {
		t.Fatal("replayed permit")
	}
	permit, e = v.PlanArchive(id, "read")
	if e != nil {
		t.Fatal(e)
	}
	now = 200
	if out, e := v.ConfirmArchive(permit, nil); e == nil || out != "" {
		t.Fatal("expired read")
	}
	if out, e := v.Archives(); e != nil || strings.Contains(out, id) {
		t.Fatal("expired listing")
	}
	if v.db.QueryRow("select count(*) from archives").Scan(&n) != nil || n != 0 {
		t.Fatal("expired archive retained")
	}
}

func TestArchiveRemoval(t *testing.T) {
	for _, action := range []string{"keep", "delete", "expire"} {
		t.Run(action, func(t *testing.T) {
			v := localVault(t, false)
			now := int64(100)
			v.clock = func() time.Time { return time.Unix(now, 0) }
			a, b := saveArchive(t, v, 200), saveArchive(t, v, 300)
			fact := func() string {
				id, e := v.AddRecord("Inventory", "fact", "", "private", 0)
				if e != nil || v.LinkArchive(a, id, 1) != nil || v.Share(id, 1, "B", "visible", 0, false) != nil {
					t.Fatal("fact")
				}
				return id
			}
			only, shared, corrected := fact(), fact(), fact()
			if v.LinkArchive(b, shared, 1) != nil {
				t.Fatal("shared evidence")
			}
			other, e := v.AddRecord("Other", "fact", "", "other", 0)
			if e != nil || v.LinkArchive(a, other, 1) == nil {
				t.Fatal("cross-space")
			}
			stale, e := v.PlanArchive(a, "delete")
			if e != nil || v.Correct(corrected, 1, "owner update") != nil {
				t.Fatal("setup")
			}
			if _, e = v.ConfirmArchive(stale, nil); e == nil {
				t.Fatal("stale deletion")
			}
			if action == "expire" {
				now = 200
			} else {
				p, e := v.PlanArchive(a, action)
				if e != nil || !strings.Contains(p.Summary(), only) || !strings.Contains(p.Summary(), shared) || strings.Contains(p.Summary(), "private") {
					t.Fatal("removal preview")
				}
				if _, e = v.ConfirmArchive(p, nil); e != nil {
					t.Fatal(e)
				}
			}
			if _, e = v.PlanArchive(a, "read"); e == nil {
				t.Fatal("removed archive readable")
			}
			if out, e := v.Inspect(only); action == "delete" {
				if e == nil {
					t.Fatal("fact survived")
				}
			} else if e != nil || !strings.Contains(out, "unsupported") {
				t.Fatal("missing evidence flag")
			}
			for _, id := range []string{shared, corrected} {
				if out, e := v.Inspect(id); e != nil || strings.Contains(out, "unsupported") {
					t.Fatal("unrelated or shared fact lost")
				}
			}
			out, e := v.BriefFor("B", "visible", nil, nil)
			if e != nil || strings.Count(string(out), "visible") != 1 {
				t.Fatal("grant invalidation")
			}
		})
	}
}

func TestArchiveRestart(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	key := make([]byte, 32)
	rand.Read(key)
	v := New(dir)
	if v.CreateEmpty(key) != nil {
		t.Fatal("vault")
	}
	defer v.Lock()
	id := saveArchive(t, v, time.Now().Unix()+600)
	permit, e := v.PlanArchive(id, "read")
	if e != nil {
		t.Fatal(e)
	}
	v.Lock()
	files, _ := filepath.Glob(filepath.Join(dir, "vault.db*"))
	if len(files) == 0 {
		t.Fatal("no database")
	}
	for _, name := range files {
		data, e := os.ReadFile(name)
		if e != nil || bytes.Contains(data, []byte("archivecanary")) {
			t.Fatal("plaintext storage")
		}
	}
	if v.Unlock(key, false) != nil {
		t.Fatal("unlock")
	}
	if _, e = v.ConfirmArchive(permit, nil); e == nil {
		t.Fatal("old permit")
	}
	if _, e = v.PlanArchive(id, "read"); e != nil {
		t.Fatal("lost archive")
	}
	if _, e = v.ConfirmArchive(nil, nil); e != domain.ErrDenied {
		t.Fatal("missing permission")
	}
}

func TestArchiveRollback(t *testing.T) {
	v := localVault(t, false)
	a := saveArchive(t, v, time.Now().Unix()+600)
	id, e := v.AddRecord("Inventory", "fact", "", "private", 0)
	if e != nil || v.LinkArchive(a, id, 1) != nil || v.Share(id, 1, "B", "visible", 0, false) != nil {
		t.Fatal("setup")
	}
	p, e := v.PlanArchive(a, "delete")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = v.db.Exec("create trigger fail_removal before delete on revisions begin select raise(abort,'fixture'); end"); e != nil {
		t.Fatal(e)
	}
	if _, e = v.ConfirmArchive(p, nil); e == nil {
		t.Fatal("partial removal")
	}
	again, e := v.PlanArchive(a, "delete")
	if e != nil || !strings.Contains(again.Summary(), id) {
		t.Fatal("evidence or record lost")
	}
	if out, e := v.BriefFor("B", "visible", nil, nil); e != nil || len(out) == 0 {
		t.Fatal("lost grant")
	}
	if _, e = v.ConfirmArchive(p, nil); e == nil {
		t.Fatal("replayed failed operation")
	}
}

func BenchmarkArchiveCycle(b *testing.B) {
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
	data := bytes.Repeat([]byte("synthetic text.\n"), 4096)
	b.SetBytes(int64(len(data)))
	until := time.Now().Unix() + 3600
	for b.Loop() {
		p, e := v.PreviewArchive("Inventory", until, data)
		if e != nil {
			b.Fatal(e)
		}
		id, e := v.ConfirmArchive(p, data)
		if e != nil {
			b.Fatal(e)
		}
		p, e = v.PlanArchive(id, "read")
		if e != nil {
			b.Fatal(e)
		}
		if s, e := v.ConfirmArchive(p, nil); e != nil || len(s) != len(data) {
			b.Fatal("read")
		}
		p, e = v.PlanArchive(id, "keep")
		if e != nil {
			b.Fatal(e)
		}
		if _, e = v.ConfirmArchive(p, nil); e != nil {
			b.Fatal(e)
		}
	}
}

func TestArchiveExpiryPreview(t *testing.T) {
	v := localVault(t, false)
	now := int64(100)
	v.clock = func() time.Time { return time.Unix(now, 0) }
	id, e := v.AddRecord("Inventory", "fact", "", "private", 0)
	if e != nil || v.LinkArchive(saveArchive(t, v, 200), id, 1) != nil || v.Share(id, 1, "B", "visible", 0, false) != nil {
		t.Fatal("fixture")
	}
	for _, tc := range []struct {
		at   int64
		want int
	}{{199, 1}, {200, 0}} {
		now = tc.at
		p, e := v.PreviewRemote("B", "read")
		if e != nil || p.ActiveGrants != tc.want {
			t.Fatalf("stale grant count at %d", now)
		}
	}
}
