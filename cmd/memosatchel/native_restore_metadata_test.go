package main

import (
	"strings"
	"testing"
	"time"
)

func TestNativeRecord(t *testing.T) {
	const id = "ABCDEFGHIJKLMNOPQRST234567"
	const row = `Record "` + id + ` rev=1 in Inventory decision expires=0"`
	const home = "Unlocked · 0 pending (inbox)\nSpace \"Inventory\"\n" + row + "\n"
	for _, tc := range []struct{ name, input, want string }{
		{"fresh", home, id},
		{"connected", home + "Connection \"B in Inventory read expires=0 capture=unavailable\"\n", id},
		{"absent", "Locked", ""},
		{"ambiguous", home + row, ""},
		{"other record", home + strings.Replace(row, "Inventory", "Personal", 1), ""},
		{"wrong kind", strings.Replace(home, "decision", "fact", 1), ""},
		{"wrong revision", strings.Replace(home, "rev=1", "rev=2", 1), ""},
		{"expires", strings.Replace(home, "expires=0", "expires=1", 1), ""},
		{"unsafe identifier", strings.Replace(home, id, id+" quit", 1), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if nativeRecord(tc.input) != tc.want {
				t.Fatal("unexpected owner record selection")
			}
		})
	}
}

func TestNativeHistory(t *testing.T) {
	const id = "ABCDEFGHIJKLMNOPQRST234567"
	const private = `Record "` + id + `" in "Inventory" · "decision" key="" current=1 expires=0
Revision 1 Private "A" at "2027-01-01T00:00:00Z" · "Transfers must be atomic. Pricing stays internal." labels=""
`
	for _, tc := range []struct {
		name, input string
		want        bool
	}{
		{"restored", private, true},
		{"wrong ID", strings.Replace(private, id, strings.Repeat("A", 26), 1), false},
		{"wrong source", strings.Replace(private, `Private "A"`, `Private "owner"`, 1), false},
		{"missing private text", strings.Replace(private, " Pricing stays internal.", "", 1), false},
		{"invalid timestamp", strings.Replace(private, "2027-01", "2027-13", 1), false},
		{"shared history", private + "Revision 1 Shared \"B\" at \"1\" · \"Transfers must be atomic.\" labels=\"\"\n", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if nativeHistory(tc.input, id) != tc.want {
				t.Fatal("unexpected restored history verdict")
			}
		})
	}
}

// Only the single expected fixture ID may enter a subsequent owner command.
func nativeRecord(home string) string {
	var id string
	for line := range strings.SplitSeq(home, "\n") {
		if !strings.HasPrefix(line, "Record") {
			continue
		}
		value, prefix := strings.CutPrefix(line, `Record "`)
		value, suffix := strings.CutSuffix(value, ` rev=1 in Inventory decision expires=0"`)
		if id != "" || !prefix || !suffix || !nativeID.MatchString(value) {
			return ""
		}
		id = value
	}
	return id
}

// Restore preserves the original author and wording, but drops share history.
func nativeHistory(inspect, id string) bool {
	if !nativeID.MatchString(id) {
		return false
	}
	const suffix = `" · "Transfers must be atomic. Pricing stays internal." labels=""
`
	body, header := strings.CutPrefix(inspect, `Record "`+id+`" in "Inventory" · "decision" key="" current=1 expires=0
Revision 1 Private "A" at "`)
	raw, wording := strings.CutSuffix(body, suffix)
	stamp, err := time.Parse(time.RFC3339, raw)
	return header && wording && err == nil && stamp.UTC().Format(time.RFC3339) == raw
}
