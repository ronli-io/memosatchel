package owner

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestRemotePreview(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	v := app.New(dir)
	c := console{vault: v}
	key := make([]byte, 32)
	rand.Read(key)
	if v.CreateEmpty(key) != nil {
		t.Fatal("vault")
	}
	defer v.Lock()
	for id, scope := range map[string]string{"Planner": "both", "Reader": "read", "Writer": "propose"} {
		if v.AddConnection(id, "Inventory", scope, 0) != nil {
			t.Fatal("connection")
		}
	}
	id, e := v.AddRecord("Inventory", "decision", "", "PrivateCanary", 0)
	if e != nil || v.Share(id, 1, "Planner", "SharedCanary", 0, false) != nil {
		t.Fatal("grant")
	}
	for _, tc := range []struct{ args, want, absent string }{
		{"Planner both", "memory:recall memory:propose", ""},
		{"Planner read", "active grants=1", "memory:propose"},
		{"Planner propose", "manual review", "memory:recall"},
		{"Reader read", "active grants=0", "memory:propose"},
		{"Writer propose", "memory:propose", "grants="},
		{"Reader both", "", ""}, {"Writer read", "", ""}, {"Planner admin", "", ""}, {"Planner read extra", "", ""}, {"../Planner read", "", ""},
	} {
		t.Run(tc.args, func(t *testing.T) {
			c.preview = []byte("old clipboard")
			out, err := c.command("remote-preview " + tc.args)
			if len(c.preview) > 0 {
				t.Fatal("stale clipboard")
			}
			if tc.want == "" {
				if err == nil || out != "" {
					t.Fatal("unsafe preview")
				}
				return
			}
			if !strings.Contains(out, "permanently disables") || err != nil || !strings.Contains(out, tc.want) || !strings.Contains(out, "Inventory") || !strings.Contains(out, "Offline") || tc.absent != "" && strings.Contains(out, tc.absent) || strings.Contains(out, "Canary") || strings.Contains(out, id) {
				t.Fatal("incorrect preview")
			}
		})
	}
	if v.Unshare(id, "Planner") != nil {
		t.Fatal("unshare")
	}
	out, e := c.command("remote-preview Planner both")
	if e != nil || !strings.Contains(out, "active grants=0") {
		t.Fatal("withdrawal")
	}
	if v.Revoke("Planner") != nil {
		t.Fatal("revoke")
	}
	if out, e = c.command("remote-preview Planner both"); e == nil || out != "" {
		t.Fatal("revoked")
	}
	v.Lock()
	if out, e = c.command("remote-preview Reader read"); e == nil || out != "" {
		t.Fatal("locked")
	}
}
