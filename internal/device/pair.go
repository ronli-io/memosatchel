// Package device prepares OpenSSH settings and handles explicit outbound MCP
// actions. It never edits authorized_keys or starts a network listener.
package device

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
	"golang.org/x/crypto/ssh"
)

var (
	safePath = regexp.MustCompile(`^/[a-zA-Z0-9_ ./+-]+$`)
	validPin = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Pair takes exactly one plain Ed25519 public key. Re-encode it without
// comments or supplied options. Only trusted owner values form the command.
func Pair(executable, dir, id, pin, public string) (string, error) {
	for _, path := range []string{executable, dir} {
		if !safePath.MatchString(path) || filepath.Clean(path) != path {
			return "", domain.ErrInvalid
		}
	}
	public = strings.TrimSuffix(public, "\n")
	if !domain.ValidName(id) || !validPin.MatchString(pin) || len(public) > 4096 ||
		!strings.HasPrefix(public, "ssh-ed25519 ") || strings.ContainsAny(public, "\r\n\x00") {
		return "", domain.ErrInvalid
	}
	key, _, opts, rest, err := ssh.ParseAuthorizedKey([]byte(public))
	if err != nil || len(opts) != 0 || len(rest) != 0 || key.Type() != ssh.KeyAlgoED25519 {
		return "", domain.ErrInvalid
	}
	return fmt.Sprintf(`restrict,command="'%s' device-stdio '%s' %s %s" %s`, executable, dir, id, pin, strings.TrimSpace(string(ssh.MarshalAuthorizedKey(key)))), nil
}
