package app

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestNoteDecision(t *testing.T) {
	for _, action := range []string{"accept", "edit", "reject"} {
		t.Run(action, func(t *testing.T) {
			v := localVault(t, true)
			first := scanFile(1, "initial")
			p, e := v.PreviewNotes("Inventory", "Notebook", first)
			if e != nil || v.CommitNotes(p, first) != nil {
				t.Fatal("seed")
			}
			var id string
			if v.db.QueryRow("select id from records").Scan(&id) != nil || v.Correct(id, 1, "localcanary") != nil || v.AddConnection("Reader", "Inventory", "read", 0) != nil || v.Share(id, 2, "Reader", "visible", 0, false) != nil {
				t.Fatal("local")
			}
			next := scanFile(2, "incomingcanary")
			plan, rows, e := v.ReviewNotes("Inventory", "Notebook", next)
			if e != nil || len(rows) != 1 || rows[0].Current != "localcanary" || rows[0].Incoming != "incomingcanary" {
				t.Fatal("evidence")
			}
			edit := ""
			if action == "edit" {
				edit = "editedcanary"
			}
			if v.DecideNote(plan, append(next, 'x'), 1, action, edit) == nil {
				t.Fatal("file changed")
			}
			if e = v.DecideNote(plan, next, 1, action, edit); e != nil {
				t.Fatal(e)
			}
			if v.DecideNote(plan, next, 1, action, edit) == nil {
				t.Fatal("replay")
			}
			p, e = v.PreviewNotes("Inventory", "Notebook", next)
			if e != nil || p.Resolved != 1 || p.Conflicts != 0 || p.Rows() != 1 {
				t.Fatal("decision forgotten")
			}
			var body string
			if v.db.QueryRow("select body from records r join revisions h on r.id=h.id and r.current=h.rev where r.id=?", id).Scan(&body) != nil || body != map[string]string{"reject": "localcanary", "accept": "incomingcanary", "edit": "editedcanary"}[action] {
				t.Fatal("result")
			}
			b, e := v.BriefFor("Reader", "visible", nil, nil)
			if e != nil || (len(b) > 0) != (action == "reject") {
				t.Fatal("grants")
			}
			events, e := v.Activity()
			if e != nil || strings.Contains(events, "canary") {
				t.Fatal("audit")
			}
			if action != "reject" {
				if v.Undo(id, 3) != nil {
					t.Fatal("undo")
				}
				if b, e := v.BriefFor("Reader", "visible", nil, nil); e != nil || len(b) != 0 {
					t.Fatal("undo restored access")
				}
			}
			rev := 4
			if action == "reject" {
				rev = 2
			}
			if v.Delete(id, rev) != nil || v.Undo(id, rev) == nil {
				t.Fatal("deleted")
			}
			var n int
			if v.db.QueryRow("select count(*) from note_decisions").Scan(&n) != nil || n != 0 {
				t.Fatal("decision retained")
			}
			if data, e := v.Export(); e != nil || bytes.Contains(data, []byte("canary")) {
				t.Fatal("deleted evidence exported")
			}
		})
	}
}

func TestCompetingEdits(t *testing.T) {
	v := localVault(t, true)
	id, e := v.AddRecord("Inventory", "fact", "transfer", "owner", 0)
	if e != nil {
		t.Fatal(e)
	}
	var choices []string
	for _, name := range []string{"Planner", "Builder"} {
		if v.AddConnection(name, "Inventory", "both", 0) != nil || v.Share(id, 1, name, "visible", 0, false) != nil {
			t.Fatal("setup")
		}
		b, e := v.Bind(name)
		if e != nil {
			t.Fatal(e)
		}
		r, e := v.Propose(b.token, domain.Proposal{Kind: "fact", Text: "choice " + name, TargetID: id, ExpectedRevision: 1, IdempotencyKey: "one"})
		if e != nil {
			t.Fatal(e)
		}
		choices = append(choices, r.ProposalID)
	}
	rows, e := v.Conflicts(0)
	if e != nil || len(rows) != 2 || rows[0].Key != "transfer" || rows[0].Current != 1 || rows[0].Previous != "owner" {
		t.Fatal("comparison")
	}
	if v.SetPaused("Planner", true) != nil {
		t.Fatal("pause")
	}
	if _, e = v.Resolve(choices[0], "accept", ""); e == nil {
		t.Fatal("paused sender")
	}
	if v.SetPaused("Planner", false) != nil {
		t.Fatal("resume")
	}
	if _, e = v.Resolve(choices[0], "edit", "amended"); e != nil {
		t.Fatal(e)
	}
	if _, e = v.Resolve(choices[1], "accept", ""); e == nil {
		t.Fatal("stale rival approved")
	}
	rows, e = v.Conflicts(0)
	if e != nil || len(rows) != 1 || rows[0].Current != 2 || rows[0].Previous != "amended" {
		t.Fatal("stale evidence")
	}
	if _, e = v.Resolve(choices[1], "reject", ""); e != nil {
		t.Fatal(e)
	}
	if rows, e = v.Conflicts(0); e != nil || len(rows) != 0 {
		t.Fatal("rejected rival")
	}
}

func TestStaleNoteDecision(t *testing.T) {
	v := localVault(t, true)
	data := scanFile(1, "initial")
	p, e := v.PreviewNotes("Inventory", "Notebook", data)
	if e != nil || v.CommitNotes(p, data) != nil {
		t.Fatal("seed")
	}
	data = scanFile(1, "alternate")
	p, rows, e := v.ReviewNotes("Inventory", "Notebook", data)
	if e != nil || len(rows) != 1 || v.Correct(rows[0].Record, 1, "owner") != nil {
		t.Fatal("review")
	}
	if v.DecideNote(p, data, 1, "accept", "") == nil {
		t.Fatal("overwrote new correction")
	}
}
