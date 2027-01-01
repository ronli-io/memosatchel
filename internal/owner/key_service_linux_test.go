//go:build linux && cgo && libsecret

package owner

import (
	"bytes"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestSecretServiceUnavailable(t *testing.T) {
	if os.Getenv("MS_TEST_ISOLATED") != "1" || os.Getenv("MS_TEST_SECRET_SERVICE") != "1" || os.Getenv("DBUS_SESSION_BUS_ADDRESS") != "" {
		t.Skip("requires a disposable container without an existing session bus")
	}
	for _, address := range []string{"", "autolaunch:", "tcp:host=localhost", "unix:path=/missing;autolaunch:", "unix:path=" + filepath.Join(t.TempDir(), "missing-bus")} {
		t.Run("unavailable", func(t *testing.T) {
			t.Setenv("DBUS_SESSION_BUS_ADDRESS", address)
			dir := t.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("XDG_RUNTIME_DIR", dir)
			checkServiceDenied(t, "test-"+rand.Text())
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

func TestSecretServiceConcurrentCreate(t *testing.T) {
	requireNativeKeyStore(t)
	id := "test-" + rand.Text()
	const attempts = 8
	results := make(chan []byte, attempts)
	start := make(chan struct{})
	for range attempts {
		go func() {
			<-start
			key, err := NewKey(id)
			if err != nil && key != nil {
				t.Error("key returned on failure")
			}
			results <- key
		}()
	}
	close(start)
	var winner []byte
	var count int
	for range attempts {
		if key := <-results; key != nil {
			defer clear(key)
			winner = key
			count++
		}
	}
	if count != 1 {
		t.Fatal("expected one creator")
	}
	checkKeyCleanup(t, id)
	got, err := LoadKey(id)
	defer clear(got)
	if err != nil || !bytes.Equal(got, winner) {
		t.Fatal("stored key changed")
	}
}
