package owner

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/app"
)

func TestCommandFailure(t *testing.T) {
	for _, tc := range []struct {
		err  error
		want string
	}{
		{fmt.Errorf("canary: %w", app.ErrUnlockFull), "free space"},
		{app.ErrHistory, "Backup or export blocked"},
		{errors.New("canary disk full"), "Denied or unavailable"},
	} {
		got := commandFailure(tc.err)
		if !strings.Contains(got, tc.want) || strings.Contains(got, "canary") {
			t.Fatal("incorrect owner failure message")
		}
	}
}
