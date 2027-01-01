//go:build (darwin && cgo) || (linux && cgo && libsecret)

package owner

import (
	"bytes"
	"crypto/rand"
	"os"
	"runtime"
	"testing"
)

func nativeKeyOptIn(platform string, getenv func(string) string) bool {
	switch platform {
	case "darwin":
		return getenv("MEMOSATCHEL_TEST_KEYCHAIN") == "1"
	case "linux":
		return getenv("MS_TEST_SECRET_SERVICE") == "1" &&
			getenv("DBUS_SESSION_BUS_ADDRESS") != "" && getenv("XDG_RUNTIME_DIR") != ""
	default:
		return false
	}
}

func requireNativeKeyStore(t *testing.T) {
	t.Helper()
	if !nativeKeyOptIn(runtime.GOOS, os.Getenv) {
		t.Skip("requires explicit opt-in on an isolated account with native key storage")
	}
}

func TestKeychainRoundTrip(t *testing.T) {
	requireNativeKeyStore(t)
	account := "test-" + rand.Text()
	key, err := NewKey(account)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(key)
	checkKeyCleanup(t, account)
	if second, err := NewKey(account); err == nil || second != nil {
		t.Fatal("duplicate add succeeded")
	}
	got, err := LoadKey(account)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(got)
	if len(key) != 32 || !bytes.Equal(key, got) {
		t.Fatal("key mismatch")
	}
}

func checkKeyCleanup(t *testing.T, account string) {
	t.Helper()
	t.Cleanup(func() {
		if err := DeleteKey(account); err != nil {
			t.Error("temporary item cleanup failed")
			return
		}
		key, err := LoadKey(account)
		defer clear(key)
		if err == nil || key != nil {
			t.Error("deleted key still available")
		}
	})
}

func TestNativeBinaryKey(t *testing.T) {
	requireNativeKeyStore(t)
	account := "test-" + rand.Text()
	key := make([]byte, keySize)
	rand.Read(key)
	defer clear(key)
	key[0], key[1], key[2], key[keySize-1] = 0, '\n', 0xff, '\n'
	if err := addKey(account, key); err != nil {
		t.Fatal("binary key creation failed")
	}
	checkKeyCleanup(t, account)
	got, err := LoadKey(account)
	defer clear(got)
	if err != nil || !bytes.Equal(key, got) {
		t.Fatal("binary key mismatch")
	}
}

func TestNativeKeyOptIn(t *testing.T) {
	for _, tc := range []struct {
		name, platform, keychain, service, bus, dir string
		want                                        bool
	}{
		{"mac disabled", "darwin", "", "1", "private", "/tmp/test", false},
		{"mac enabled", "darwin", "1", "", "", "", true},
		{"linux disabled", "linux", "1", "", "private", "/tmp/test", false},
		{"linux missing bus", "linux", "", "1", "", "/tmp/test", false},
		{"linux missing runtime", "linux", "", "1", "private", "", false},
		{"linux enabled", "linux", "", "1", "private", "/tmp/test", true},
		{"unknown", "other", "1", "1", "private", "/tmp/test", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{"MEMOSATCHEL_TEST_KEYCHAIN": tc.keychain, "MS_TEST_SECRET_SERVICE": tc.service, "DBUS_SESSION_BUS_ADDRESS": tc.bus, "XDG_RUNTIME_DIR": tc.dir}
			if nativeKeyOptIn(tc.platform, func(k string) string { return env[k] }) != tc.want {
				t.Fatal("unexpected opt-in decision")
			}
		})
	}
}
