//go:build !darwin

package owner

import (
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestNoDesktopClipboardFallback(t *testing.T) {
	if n, err := (clipboard{}).Write([]byte("synthetic")); n != 0 || err != domain.ErrUnavailable {
		t.Fatal("unsupported clipboard must fail closed")
	}
}
