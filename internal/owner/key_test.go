package owner

import (
	"strings"
	"testing"
)

func TestRejectInvalidAccount(t *testing.T) {
	for _, account := range []string{"", "bad\x00id", "*", "has spaces", strings.Repeat("a", 129)} {
		for _, operation := range []func(string) ([]byte, error){NewKey, LoadKey} {
			if key, err := operation(account); err == nil || key != nil {
				t.Fatal("invalid account accepted")
			}
		}
		if DeleteKey(account) == nil {
			t.Fatal("invalid delete accepted")
		}
	}
}
