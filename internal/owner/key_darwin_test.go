//go:build darwin && cgo

package owner

import (
	"bytes"
	"crypto/rand"
	"os"
	"testing"
)

func TestKeychainRoundTrip(t *testing.T) {
	if os.Getenv("MEMOSATCHEL_TEST_KEYCHAIN") != "1" {
		t.Skip("requires explicit access to a local test Keychain")
	}
	account := "test-" + rand.Text()
	key, err := NewKey(account)
	if err != nil {
		t.Fatal(err)
	}
	defer clear(key)
	defer func() {
		if err := DeleteKey(account); err != nil {
			t.Error(err)
		}
	}()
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
