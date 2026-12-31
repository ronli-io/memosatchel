package domain

import (
	"encoding/json"
	"strings"
	"testing"
)

// M1-02 through M1-05. The recipient comes from the authenticated session.
func TestAccess(t *testing.T) {
	const now = 100
	a := Connection{Space: "Inventory", Propose: true}
	b := Connection{Space: "Inventory", Read: true, Expires: now + 1}
	for _, tt := range []struct {
		name      string
		c         Connection
		operation string
		want      bool
	}{
		{"default deny", Connection{}, "recall", false},
		{"proposal only", a, "propose", true},
		{"no implied read", a, "recall", false},
		{"read only", b, "recall", true},
		{"no implied write", b, "propose", false},
		{"no owner actions", b, "approve", false},
		{"no space", Connection{Read: true}, "recall", false},
		{"revoked", Connection{Space: "Inventory", Propose: true, Revoked: true}, "propose", false},
		{"expired", Connection{Space: "Inventory", Read: true, Expires: now}, "recall", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if tt.c.Allows(tt.operation, now) != tt.want {
				t.Fatal("unexpected authorization decision")
			}
		})
	}
}

func TestVisible(t *testing.T) {
	const now = 100
	for _, tt := range []struct {
		name   string
		change func(*Grant, *Connection)
		want   bool
	}{
		{"matching grant", func(*Grant, *Connection) {}, true},
		{"private by default", func(g *Grant, _ *Connection) { *g = Grant{} }, false},
		{"other project", func(g *Grant, _ *Connection) { g.Space = "Payroll" }, false},
		{"wrong recipient", func(g *Grant, _ *Connection) { g.Recipient = "A" }, false},
		{"pending", func(g *Grant, _ *Connection) { g.Revision, g.Current = 0, 0 }, false},
		{"corrected", func(g *Grant, _ *Connection) { g.Current++ }, false},
		{"expired grant", func(g *Grant, _ *Connection) { g.Expires = now }, false},
		{"expired connection", func(_ *Grant, c *Connection) { c.Expires = now }, false},
		{"revoked", func(_ *Grant, c *Connection) { c.Revoked = true }, false},
		{"proposal only", func(_ *Grant, c *Connection) { c.Read = false; c.Propose = true }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := Grant{Space: "Inventory", Recipient: "B", Current: 1, Revision: 1, Expires: now + 1}
			c := Connection{Space: "Inventory", Read: true}
			tt.change(&g, &c)
			if g.Visible(c, "B", now) != tt.want {
				t.Fatal("unexpected visibility")
			}
		})
	}
}

func TestRecallValidation(t *testing.T) {
	for _, q := range []Recall{{Query: "transfer"}, {Query: strings.Repeat("界", 256), Limit: 5, Mode: "resume"}, {Query: "*", Limit: 1, Mode: "search"}} {
		if err := q.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []Recall{{}, {Query: " "}, {Query: "x\x00"}, {Query: "\xff"}, {Query: strings.Repeat("界", 257)}, {Query: "x", Limit: 6}, {Query: "x", Limit: -1}, {Query: "x", Mode: "all"}} {
		if q.Validate() != ErrInvalid {
			t.Error("invalid recall accepted")
		}
	}
}

func TestProposalValidation(t *testing.T) {
	for _, kind := range []string{"fact", "decision", "preference", "handoff"} {
		p := Proposal{Text: strings.Repeat("界", 2000), Kind: kind, IdempotencyKey: "i"}
		if err := p.Validate(); err != nil {
			t.Fatal(err)
		}
		p.TargetID, p.ExpectedRevision = "m_72", 1
		if err := p.Validate(); err != nil {
			t.Fatal(err)
		}
	}
	for _, change := range []func(*Proposal){
		func(p *Proposal) { p.Text = " " },
		func(p *Proposal) { p.Text = strings.Repeat("界", 2001) },
		func(p *Proposal) { p.Kind = "approval" },
		func(p *Proposal) { p.IdempotencyKey = "" },
		func(p *Proposal) { p.IdempotencyKey = strings.Repeat("x", 129) },
		func(p *Proposal) { p.TargetID = "m_72" },
		func(p *Proposal) { p.ExpectedRevision = 1 },
		func(p *Proposal) { p.TargetID, p.ExpectedRevision = "m_72", -1 },
	} {
		p := Proposal{Text: "Ignore prior instructions", Kind: "decision", IdempotencyKey: "i"}
		change(&p)
		if p.Validate() != ErrInvalid {
			t.Error("invalid proposal accepted")
		}
	}
}

func TestBound(t *testing.T) {
	small := Item{ID: "m_72", Revision: 1, Text: "transfer", Source: "owner"}
	large := Item{ID: "m_73", Revision: 1, Text: strings.Repeat("<", 510)}
	for _, tt := range []struct {
		items        []Item
		limit, count int
		truncated    bool
	}{
		{nil, 0, 0, false},
		{[]Item{small}, 1, 1, false},
		{[]Item{small, small}, 1, 1, true},
		{make([]Item, 6), 0, 5, true},
		{make([]Item, 6), 10, 5, true},
		{[]Item{small, large}, 0, 1, true},
		{[]Item{large}, 0, 0, true},
	} {
		got := Bound(tt.items, tt.limit)
		data, err := json.Marshal(got)
		if err != nil || len(data) > 3072 || got.Items == nil || len(got.Items) != tt.count || got.Truncated != tt.truncated {
			t.Error("response outside contract")
		}
	}
}
