//go:build !cgo || (!darwin && (!linux || !libsecret))

package owner

import "testing"

func TestUnsupportedKeyStore(t *testing.T) {
	const account = "fixture"
	for _, operation := range []func(string) ([]byte, error){NewKey, LoadKey} {
		if key, err := operation(account); err == nil || key != nil {
			t.Fatal("unexpected key fallback")
		}
	}
	if DeleteKey(account) == nil {
		t.Fatal("delete should be unavailable")
	}
}
