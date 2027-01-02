package device

import (
	"encoding/json"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestClientRejectsUnsafeInput(t *testing.T) {
	base := [4]string{"vault.example", "ms_owner", "/keys/id", "/keys/hosts"}
	for i, values := range [][]string{
		{"", "-v", ".example", "host.", "a..b", "a.-b", "bad-.host", "user@host", "host:22", "host\n", "fe80::1%en0", strings.Repeat("a", 64), strings.Repeat("abc.", 64) + "a"},
		{"", "-o", "a b", "a@b", "User\n", "$(id)", "x:y"},
		{"", "/", "../keys/id", "/keys/../id", "/keys//id", "/keys/id/", "/keys/%h", "/keys/~", "/keys/${HOME}", "/keys/id\x00", "/keys/id\n", "/keys/hosts"},
		{"", "relative", "/keys/../hosts", "/keys/%h", "/keys/${HOME}", "/keys/host\" file", "/keys/host\\file", "/keys/id"},
	} {
		for _, bad := range values {
			args := base
			args[i] = bad
			if out, err := Client(args[0], args[1], args[2], args[3]); err == nil || len(out) != 0 {
				t.Errorf("accepted field %d value %q", i, bad)
			}
		}
	}
}

func TestClient(t *testing.T) {
	const key = "/tmp/Device Key/id_ed25519"
	const hosts = "/tmp/Device Key/known_hosts"
	for _, host := range []string{"vault.example", "192.0.2.1", "2001:db8::1"} {
		t.Run(host, func(t *testing.T) {
			out, err := Client(host, "ms_owner", key, hosts)
			if err != nil {
				t.Fatal(err)
			}
			var cfg struct {
				Servers map[string]struct {
					Command string
					Args    []string
				} `json:"mcpServers"`
			}
			if err := json.Unmarshal(out, &cfg); err != nil {
				t.Fatal(err)
			}
			entry := cfg.Servers["MemoSatchel"]
			args := entry.Args
			if len(cfg.Servers) != 1 || entry.Command != "/usr/bin/ssh" || len(args) < 4 ||
				!slices.Equal(args[:2], []string{"-F", "/dev/null"}) ||
				!slices.Equal(args[len(args)-2:], []string{host, "memosatchel-v1"}) {
				t.Fatal("unexpected transport")
			}
			for _, option := range []string{"StrictHostKeyChecking=yes", "IdentityAgent=none", "BatchMode=yes", "ClearAllForwardings=yes", "ControlPath=none", "IdentitiesOnly=yes", "UpdateHostKeys=no", "PreferredAuthentications=publickey"} {
				if !slices.Contains(args, option) {
					t.Errorf("missing %s", option)
				}
			}
			if _, err := os.Stat(entry.Command); os.IsNotExist(err) {
				t.Log("OpenSSH unavailable, skipped optional offline parser check")
				return
			}
			// -G expands configuration only. No SSH server, keys or network required.
			cmd := exec.CommandContext(t.Context(), entry.Command, append([]string{"-G"}, args...)...)
			cmd.Env = []string{"HOME=" + t.TempDir(), "LC_ALL=C"}
			settings, err := cmd.Output()
			if err != nil {
				t.Fatal(err)
			}
			lines := strings.Split(string(settings), "\n")
			for _, line := range []string{
				"user ms_owner", "port 22", "identityfile " + key, "userknownhostsfile " + hosts,
				"globalknownhostsfile /dev/null", "identityagent none", "forwardagent no",
				"forwardx11 no", "connecttimeout 10", "serveraliveinterval 15", "serveralivecountmax 2",
			} {
				if !slices.Contains(lines, line) {
					t.Errorf("unexpected SSH setting for %s", strings.Fields(line)[0])
				}
			}
			for _, prefix := range []string{"identityfile ", "userknownhostsfile "} {
				if strings.Count("\n"+string(settings), "\n"+prefix) != 1 {
					t.Fatalf("unexpected %s fallback", prefix)
				}
			}
		})
	}
}
