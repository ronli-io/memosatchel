//go:build linux && cgo && libsecret

package owner

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestSecretServiceUnavailable(t *testing.T) {
	for _, address := range []string{"", "autolaunch:", "tcp:host=localhost", "unix:path=/missing;autolaunch:"} {
		t.Run("unavailable", func(t *testing.T) {
			t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)
			t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
			checkServiceDenied(t, "test-unavailable")
		})
	}
}

func checkServiceDenied(t *testing.T, id string) {
	t.Helper()
	for _, operation := range []func(string) ([]byte, error){NewKey, LoadKey} {
		if key, err := operation(id); key != nil || err == nil {
			t.Fatal("key store did not fail closed")
		}
	}
	if DeleteKey(id) == nil {
		t.Fatal("delete unexpectedly succeeded")
	}
}

// The harness invokes this binary in separate private bus sessions with the
// same disposable keyring home. No key is passed between test processes.
func TestSecretServiceRestart(t *testing.T) {
	requireNativeKeyStore(t)
	dir := filepath.Join(os.Getenv("HOME"), "restart")
	stage := os.Getenv("MS_TEST_KEY_STAGE")
	if stage == "create" {
		if Init(dir) != nil {
			t.Fatal("initialize disposable vault")
		}
		return
	}
	if stage != "reopen" && stage != "locked" {
		t.Skip("requires lifecycle harness")
	}
	raw, err := os.ReadFile(filepath.Join(dir, "vault.id"))
	if err != nil {
		t.Fatal("missing synthetic account")
	}
	id := string(raw)
	if stage == "locked" {
		checkServiceDenied(t, id)
		return
	}
	key, err := LoadKey(id)
	if err != nil {
		t.Fatal("reload key after restart")
	}
	defer clear(key)
	v := app.New(dir)
	defer v.Lock()
	if v.Unlock(key, false) != nil {
		t.Fatal("reopen encrypted fixture")
	}
	checkKeyCleanup(t, id)
}
