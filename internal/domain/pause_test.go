package domain

import "testing"

// M4-01. Only the owner can change capture settings. A pause is reversible
// for an otherwise active writer and does not withdraw existing grants.
func TestCapturePause(t *testing.T) {
	const now = 100
	for _, tc := range []struct {
		name                       string
		connection                 Connection
		configure, propose, recall bool
	}{
		{"default deny", Connection{}, false, false, false},
		{"active", Connection{Space: "Inventory", Read: true, Propose: true}, true, true, true},
		{"paused", Connection{Space: "Inventory", Read: true, Propose: true, Paused: true, Expires: now + 1}, true, false, true},
		{"paused writer", Connection{Space: "Inventory", Propose: true, Paused: true}, true, false, false},
		{"reader", Connection{Space: "Inventory", Read: true, Paused: true}, false, false, true},
		{"expired", Connection{Space: "Inventory", Read: true, Propose: true, Paused: true, Expires: now}, false, false, false},
		{"revoked", Connection{Space: "Inventory", Read: true, Propose: true, Paused: true, Revoked: true}, false, false, false},
		{"missing space", Connection{Read: true, Propose: true, Paused: true}, false, false, false},
		{"malformed space", Connection{Space: " ", Propose: true, Paused: true}, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tc.connection
			if c.CanConfigureCapture(now) != tc.configure || c.Allows("propose", now) != tc.propose || c.Allows("recall", now) != tc.recall {
				t.Fatal("unexpected capture permissions")
			}
			g := Grant{Space: "Inventory", Recipient: "Planner", Current: 1, Revision: 1}
			if g.Visible(c, "Planner", now) != tc.recall {
				t.Fatal("unexpected grant visibility")
			}
			if c.Allows("resume", now) || c.Allows("pause", now) {
				t.Fatal("connection granted owner action")
			}
		})
	}
}
