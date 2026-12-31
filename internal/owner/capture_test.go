package owner

import (
	"crypto/rand"
	"os"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestCaptureConsent(t *testing.T) {
	dir := t.TempDir()
	if os.Chmod(dir, 0700) != nil {
		t.Fatal("permissions")
	}
	v := app.New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if v.Unlock(key, true) != nil {
		t.Fatal("fixture")
	}
	defer v.Lock()
	c := console{vault: v}
	for _, tc := range []struct{ cmd, want string }{
		{"auto A confirm", ""}, {"auto B on", ""}, {"auto A on", "Use metric units."}, {"home", "capture=manual"}, {"auto A confirm", ""},
		{"auto A on", "all sessions"}, {"auto C confirm", ""}, {"auto A confirm", ""},
		{"auto A on", "auto A confirm"}, {"auto A confirm", "enabled"}, {"home", "capture=automatic"},
		{"pause A", "Paused"}, {"home", "capture=paused"}, {"auto A on", ""}, {"resume A", "manual"}, {"home", "capture=manual"},
		{"pause A extra", ""}, {"resume B", ""}, {"auto A on", "private"}, {"lock", "Locked"}, {"auto A confirm", ""},
	} {
		out, e := c.command(tc.cmd)
		if (tc.want == "") != (e != nil) || !strings.Contains(out, tc.want) {
			t.Errorf("unexpected outcome for %s", tc.cmd)
		}
	}
}
