package owner

import (
	"bytes"
	"os"
	"os/exec"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// This replaces the general pasteboard. Only use a disposable hosted runner.
func TestHostedClipboard(t *testing.T) {
	if os.Getenv("MS_TEST_CLIPBOARD") != "1" {
		t.Skip("requires disposable hosted clipboard")
	}
	if os.Getenv("GITHUB_ACTIONS") != "true" || os.Getenv("RUNNER_ENVIRONMENT") != "github-hosted" {
		t.Fatal("refusing to use a personal clipboard")
	}
	c := testConsole(t)
	const approved = "Dispatch café orders"
	id, err := c.vault.AddRecord("Inventory", "fact", "", "Private instruction", 0)
	if err != nil || c.vault.Share(id, 1, "B", approved, 0, false) != nil {
		t.Fatal("seed synthetic brief")
	}
	paste := func(want []byte) {
		t.Helper()
		cmd := exec.Command("/usr/bin/pbpaste")
		cmd.Env = []string{"LANG=en_US.UTF-8"}
		got, err := cmd.Output()
		if err != nil || !bytes.Equal(got, want) {
			t.Fatal("pasteboard differs from expected bytes")
		}
	}
	marker := []byte("Synthetic clipboard marker")
	for _, withdraw := range []bool{false, true} {
		if _, err := (clipboard{}).Write(marker); err != nil {
			t.Fatal("marker write failed")
		}
		if _, err := c.command("preview dispatch"); err != nil || !bytes.Contains(c.preview, []byte(approved)) || bytes.Contains(c.preview, []byte("Private instruction")) {
			t.Fatal("unexpected preview")
		}
		expected := bytes.Clone(c.preview)
		if withdraw {
			if err := c.vault.Unshare(id, "B"); err != nil {
				t.Fatal("withdraw failed")
			}
			expected = marker
		}
		_, err := c.command("copy")
		if (!withdraw && err != nil) || (withdraw && err != domain.ErrConflict) || c.preview != nil {
			t.Fatal("unexpected copy decision")
		}
		paste(expected)
	}
}
