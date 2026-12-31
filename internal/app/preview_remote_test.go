package app

import (
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestPreviewRemoteExpiry(t *testing.T) {
	v := localVault(t, true)
	now := int64(100)
	v.clock = func() time.Time { return time.Unix(now, 0) }
	if v.AddConnection("Planner", "Inventory", "both", 130) != nil || v.AddConnection("Other", "Inventory", "read", 0) != nil {
		t.Fatal("connections")
	}
	for _, row := range []struct {
		record, grant int64
		recipient     string
	}{{110, 0, "Planner"}, {0, 120, "Planner"}, {0, 0, "Other"}} {
		id, e := v.AddRecord("Inventory", "decision", "", "private", row.record)
		if e != nil || v.Share(id, 1, row.recipient, "shared", row.grant, false) != nil {
			t.Fatal("fixture")
		}
	}
	for _, tc := range []struct {
		at   int64
		want int
	}{{100, 2}, {110, 1}, {120, 0}} {
		now = tc.at
		p, err := v.PreviewRemote("Planner", "both")
		if err != nil || p.ActiveGrants != tc.want || p.Expires != 130 {
			t.Errorf("incorrect snapshot at %d", now)
		}
	}
	now = 130
	p, err := v.PreviewRemote("Planner", "both")
	if err != domain.ErrDenied || len(p.Scopes) != 0 || p.Space != "" {
		t.Fatal("expired connection preview")
	}
}
