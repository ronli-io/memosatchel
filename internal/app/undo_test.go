package app

import (
	"strings"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestUndoPrivateRevision(t *testing.T) {
	v := localVault(t, true)
	if err := v.AddConnection("Planner", "Inventory", "both", 0); err != nil {
		t.Fatal(err)
	}
	id, err := v.AddRecord("Inventory", "decision", "transfer", "privatecanary", 0)
	if err != nil {
		t.Fatal(err)
	}
	archive := saveArchive(t, v, time.Now().Unix()+600)
	if v.LinkArchive(archive, id, 1) != nil || v.Share(id, 1, "Planner", "original", 0, false) != nil || v.Correct(id, 1, "replacement") != nil || v.Share(id, 2, "Planner", "latest", 0, false) != nil {
		t.Fatal("revision setup")
	}
	if err = v.Undo(id, 2); err != nil {
		t.Fatal(err)
	}
	var current, count int
	var body, source string
	err = v.db.QueryRow(`select r.current,h.body,h.source,(select count(*) from revisions where id=r.id)
 from records r join revisions h on h.id=r.id and h.rev=r.current where r.id=?`, id).Scan(&current, &body, &source, &count)
	if err != nil || current != 3 || count != 3 || body != "privatecanary" || source != "owner" {
		t.Fatal("undo must append one private owner revision")
	}
	for _, q := range []string{"original", "latest", "privatecanary"} {
		if data, err := v.BriefFor("Planner", q, nil, nil); err != nil || len(data) != 0 {
			t.Fatal("undo exposed text")
		}
	}
	for _, stmt := range []string{"select count(*) from grants where id=?", "select count(*) from ftsPlanner where id=?", "select count(*) from archive_links where record_id=? and rev=3"} {
		if err = v.db.QueryRow(stmt, id).Scan(&count); err != nil || count != 0 {
			t.Fatal("stale authority, index or evidence link")
		}
	}
	events, err := v.Activity()
	if err != nil || !strings.Contains(events, "owner undo") || !strings.Contains(events, id+"@3") || strings.Contains(events, "privatecanary") || strings.Contains(events, "replacement") {
		t.Fatal("unexpected audit metadata")
	}
	if err = v.Undo(id, 2); err != domain.ErrConflict {
		t.Fatal("stale replay")
	}
	if err = v.Delete(id, 3); err != nil {
		t.Fatal(err)
	}
	if err = v.Undo(id, 3); err != domain.ErrConflict {
		t.Fatal("resurrected record")
	}
	if err = v.db.QueryRow("select count(*) from revisions where id=?", id).Scan(&count); err != nil || count != 0 {
		t.Fatal("retained undo history")
	}
}

func TestUndoUnsupported(t *testing.T) {
	for _, mode := range []string{"linked", "removed", "historic", "active", "relinked"} {
		t.Run(mode, func(t *testing.T) {
			v := localVault(t, true)
			id, e := v.AddRecord("Inventory", "fact", "", "original", 0)
			if e != nil {
				t.Fatal(e)
			}
			a := saveArchive(t, v, time.Now().Unix()+600)
			if v.LinkArchive(a, id, 1) != nil {
				t.Fatal("link fixture")
			}
			remove := func(a string) {
				t.Helper()
				p, e := v.PlanArchive(a, "keep")
				if e != nil {
					t.Fatal(e)
				}
				if _, e = v.ConfirmArchive(p, nil); e != nil {
					t.Fatal(e)
				}
			}
			if mode == "linked" || mode == "removed" {
				remove(a)
			}
			if v.Correct(id, 1, "second") != nil {
				t.Fatal("correct")
			}
			if mode == "relinked" && v.LinkArchive(a, id, 2) != nil {
				t.Fatal("relink")
			}
			if mode == "historic" {
				remove(a)
			}
			if mode == "linked" || mode == "removed" {
				second := saveArchive(t, v, time.Now().Unix()+600)
				if v.LinkArchive(second, id, 2) != nil {
					t.Fatal("second link")
				}
				if mode == "removed" {
					remove(second)
				}
			}
			if v.Undo(id, 2) != nil {
				t.Fatal("undo fixture")
			}
			if info, err := v.Inspect(id); err != nil || !strings.Contains(info, "unsupported") {
				t.Fatal("lost evidence warning")
			}
		})
	}
}

func TestUndoRejects(t *testing.T) {
	for _, tc := range []struct {
		name     string
		expected int
		want     error
	}{
		{"initial", 1, domain.ErrInvalid},
		{"negative", -1, domain.ErrInvalid},
		{"future", 3, domain.ErrConflict},
		{"expired", 2, domain.ErrDenied},
		{"locked", 2, domain.ErrLocked},
		{"missing revision", 2, domain.ErrConflict},
		{"unsafe history", 2, domain.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := localVault(t, true)
			now := int64(100)
			v.clock = func() time.Time { return time.Unix(now, 0) }
			id, e := v.AddRecord("Inventory", "fact", "", "prior", 200)
			if e != nil {
				t.Fatal(e)
			}
			if tc.name != "initial" && v.Correct(id, 1, "current") != nil {
				t.Fatal("setup")
			}
			switch tc.name {
			case "expired":
				now = 200
			case "locked":
				v.Lock()
			case "missing revision":
				_, e = v.db.Exec("delete from revisions where id=? and rev=1", id)
			case "unsafe history":
				_, e = v.db.Exec("update revisions set body='password=synthetic' where id=? and rev=1", id)
			}
			if e != nil {
				t.Fatal(e)
			}
			if err := v.Undo(id, tc.expected); err != tc.want {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
		})
	}
}

func TestUndoRollback(t *testing.T) {
	v := localVault(t, true)
	id, e := v.AddRecord("Inventory", "fact", "", "prior", 0)
	if e != nil || v.AddConnection("Planner", "Inventory", "both", 0) != nil || v.Correct(id, 1, "current") != nil || v.Share(id, 2, "Planner", "visible", 0, false) != nil {
		t.Fatal("setup")
	}
	if _, e = v.db.Exec("create trigger fail_undo before insert on events when new.operation='undo' begin select raise(abort,'fixture'); end"); e != nil {
		t.Fatal(e)
	}
	if e = v.Undo(id, 2); e == nil {
		t.Fatal("expected rollback")
	}
	if data, e := v.BriefFor("Planner", "visible", nil, nil); e != nil || !strings.Contains(string(data), "revision 2") {
		t.Fatal("rollback lost revision or grant")
	}
}
