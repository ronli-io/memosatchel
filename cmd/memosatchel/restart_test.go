//go:build darwin || linux

package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

// TestOwnerChild serves a synthetic vault until the parent signals abrupt
// exit. Deliberately skip listener and vault cleanup, leaving the socket.
func TestOwnerChild(t *testing.T) {
	if os.Getenv("MS_TEST_OWNER_CHILD") != "1" {
		return
	}
	key := make([]byte, 32)
	if _, err := io.ReadFull(os.Stdin, key); err != nil {
		os.Exit(2)
	}
	dir, err := os.Getwd()
	if err != nil {
		os.Exit(7)
	}
	v := app.New(dir)
	err = v.Unlock(key, false)
	clear(key)
	if err != nil {
		os.Exit(3)
	}
	if _, err := v.Listen(); err != nil {
		os.Exit(4)
	}
	if _, err := os.Stdout.Write([]byte{1}); err != nil {
		os.Exit(5)
	}
	var signal [1]byte
	if _, err := io.ReadFull(os.Stdin, signal[:]); err != nil || signal[0] != 1 {
		os.Exit(6)
	}
	os.Exit(86)
}

func TestOwnerCrashRestart(t *testing.T) {
	d := newDemo(t)
	defer clear(d.key)
	const approved = "Dispatch order"
	id, err := d.vault.AddRecord("Inventory", "fact", "", "Private instruction", 0)
	if err != nil || d.vault.Share(id, 1, "B", approved, 0, false) != nil {
		t.Fatal("seed synthetic reader")
	}
	d.stop()

	cmd := exec.CommandContext(d.ctx, os.Args[0], "-test.run=^TestOwnerChild$")
	cmd.Dir = d.dir
	cmd.Env = []string{"MS_TEST_OWNER_CHILD=1"}
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		in.Close()
		if cmd.ProcessState == nil {
			cmd.Wait()
		}
	})
	var ready [1]byte
	if _, err := in.Write(d.key); err != nil {
		t.Fatal("owner key pipe")
	}
	if _, err := io.ReadFull(out, ready[:]); err != nil || ready[0] != 1 {
		t.Fatal("owner startup")
	}

	// Keep the same SDK client and stdio bridge through every transition.
	reader := launch(t, d.ctx, d.dir, "B", "memory_recall")
	check := func(code string, count int) {
		t.Helper()
		result := reader("memory_recall", map[string]any{"query": "dispatch"})
		if code != "" {
			if len(result) != 1 || result["error"] != code {
				t.Fatalf("expected only %s", code)
			}
			return
		}
		items, ok := result["items"].([]any)
		if !ok || len(items) != count || result["truncated"] != false {
			t.Fatal("unexpected reader response")
		}
		if count > 0 {
			item, ok := items[0].(map[string]any)
			if !ok || item["id"] != id || item["text"] != approved {
				t.Fatal("unexpected shared wording")
			}
		}
	}

	check("", 1)
	if _, err := in.Write([]byte{1}); err != nil {
		t.Fatal("owner exit signal")
	}
	var exit *exec.ExitError
	if !errors.As(cmd.Wait(), &exit) || exit.ExitCode() != 86 {
		t.Fatal("unexpected owner exit")
	}
	check("unavailable", 0)
	if info, err := os.Lstat(filepath.Join(d.dir, "vault.sock")); err != nil || info.Mode()&os.ModeSocket == 0 {
		t.Fatal("expected a stale socket after owner exit")
	}
	restarted := app.New(d.dir)
	stop, err := restarted.Listen()
	if err != nil {
		t.Fatal("failed to restart after abrupt owner exit", err)
	}
	t.Cleanup(stop)
	check("locked", 0)
	if err := restarted.Unlock(d.key, false); err != nil {
		t.Fatal("restart unlock")
	}
	check("", 1)
	if err := restarted.Unshare(id, "B"); err != nil {
		t.Fatal("withdraw reader grant")
	}
	check("", 0)
}
