package device

import (
	"encoding/json"
	"net/netip"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
)

var (
	clientLabel = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)
	clientUser  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.-]{0,63}$`)
	clientPath  = regexp.MustCompile(`^/[A-Za-z0-9._ /-]+$`)
)

func clientHost(host string) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Zone() == ""
	}
	if len(host) > 253 {
		return false
	}
	for _, label := range strings.Split(host, ".") {
		if !clientLabel.MatchString(label) {
			return false
		}
	}
	return true
}

func clientFile(path string) bool {
	// OpenSSH parses -o values as configuration and expands tokens even
	// without a shell. Quote spaces and allow no escapes or substitutions.
	return clientPath.MatchString(path) && filepath.Clean(path) == path
}

// Client renders a stdio MCP entry without reading files or opening a connection.
// The owner supplies a dedicated device key and independently pinned host file.
func Client(host, user, key, knownHosts string) ([]byte, error) {
	args, err := arguments(host, user, key, knownHosts)
	if err != nil {
		return nil, err
	}
	entry := struct {
		Command string   `json:"command"`
		Args    []string `json:"args"`
	}{"/usr/bin/ssh", args}
	return json.MarshalIndent(map[string]any{"mcpServers": map[string]any{"MemoSatchel": entry}}, "", "  ")
}

func arguments(host, user, key, knownHosts string) ([]string, error) {
	if !clientHost(host) || !clientUser.MatchString(user) ||
		!clientFile(key) || !clientFile(knownHosts) || key == knownHosts {
		return nil, domain.ErrInvalid
	}
	args := []string{"-F", "/dev/null", "-T", "-x", "-a", "-p", "22", "-l", user}
	for _, option := range []string{
		"BatchMode=yes", "PreferredAuthentications=publickey",
		"IdentitiesOnly=yes", "IdentityAgent=none", "CertificateFile=none",
		`IdentityFile="` + key + `"`,
		"StrictHostKeyChecking=yes", "UpdateHostKeys=no", "VerifyHostKeyDNS=no",
		"GlobalKnownHostsFile=/dev/null", `UserKnownHostsFile="` + knownHosts + `"`,
		"ClearAllForwardings=yes", "ControlMaster=no", "ControlPath=none",
		"ConnectTimeout=10", "ConnectionAttempts=1", "ServerAliveInterval=15", "ServerAliveCountMax=2",
	} {
		args = append(args, "-o", option)
	}
	return append(args, host, "memosatchel-v1"), nil
}
