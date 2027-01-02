package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"encoding/pem"
	"log/slog"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/device"
	"github.com/ronli-io/memosatchel/internal/domain"
	"golang.org/x/crypto/ssh"
)

// Test-only SSH peer over anonymous pipes. No listener or user keys.
// Accept one synthetic identity and one fixed exec request.
type devicePipe struct{ net.Conn }

func (devicePipe) Read(p []byte) (int, error)  { return os.Stdin.Read(p) }
func (devicePipe) Write(p []byte) (int, error) { return os.Stdout.Write(p) }
func (devicePipe) Close() error                { return os.Stdout.Close() }
func (devicePipe) LocalAddr() net.Addr         { return &net.UnixAddr{Name: "fixture"} }
func (devicePipe) RemoteAddr() net.Addr        { return &net.UnixAddr{Name: "client"} }

func TestDevicePeer(t *testing.T) {
	if os.Getenv("MS_TEST_DEVICE") != "peer" {
		return
	}
	if !serveDevicePeer() {
		os.Exit(2)
	}
	os.Exit(0)
}

func serveDevicePeer() bool {
	read := func(file string) []byte { data, _ := os.ReadFile(file); return data }
	host, err := ssh.ParsePrivateKey(read("host"))
	if err != nil {
		return false
	}
	config := &ssh.ServerConfig{PublicKeyCallback: func(c ssh.ConnMetadata, key ssh.PublicKey) (*ssh.Permissions, error) {
		if c.User() != "fixture" || !bytes.Equal(ssh.MarshalAuthorizedKey(key), read("client.pub")) {
			return nil, domain.ErrDenied
		}
		return &ssh.Permissions{}, nil
	}}
	config.AddHostKey(host)
	conn, channels, global, err := ssh.NewServerConn(devicePipe{}, config)
	if err != nil {
		return false
	}
	defer conn.Close()
	go ssh.DiscardRequests(global)
	incoming, ok := <-channels
	if !ok || incoming.ChannelType() != "session" {
		return false
	}
	channel, requests, err := incoming.Accept()
	if err != nil {
		return false
	}
	defer channel.Close()
	for r := range requests {
		var payload struct{ Command string }
		if r.Type != "exec" {
			r.Reply(false, nil)
			continue
		}
		if ssh.Unmarshal(r.Payload, &payload) != nil || payload.Command != "memosatchel-v1" {
			return false
		}
		r.Reply(true, nil)
		cmd := exec.Command(os.Args[0], "-test.run=^TestDeviceHelper$")
		cmd.Env = append(os.Environ(), "SSH_ORIGINAL_COMMAND="+payload.Command)
		cmd.Stdin = channel
		cmd.Stdout = channel
		if cmd.Run() != nil {
			return false
		}
		channel.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{0}))
		return true
	}
	return false
}

func TestDeviceHelper(t *testing.T) {
	if os.Getenv("MS_TEST_DEVICE") != "peer" {
		return
	}
	if run(t.Context(), []string{"device-stdio", os.Getenv("MS_DIR"), os.Getenv("MS_ID"), os.Getenv("MS_PIN")}) != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

func TestDeviceRejectsCommand(t *testing.T) {
	for _, tc := range [][2]string{{"", ""}, {"owner", ""}, {"memosatchel-v1 extra", ""}, {"memosatchel-v1", "tty"}} {
		t.Setenv("SSH_ORIGINAL_COMMAND", tc[0])
		t.Setenv("SSH_TTY", tc[1])
		if err := run(t.Context(), []string{"device-stdio", "unused", "A", "dummy"}); err != domain.ErrDenied {
			t.Fatal("accepted invalid request")
		}
	}
}

func deviceSession(t *testing.T, d demo, id string, wrongHost bool) *sdk.ClientSession {
	t.Helper()
	dir := t.TempDir()
	write := func(name string, data []byte) {
		if err := os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"client", "host"} {
		pub, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := ssh.MarshalPrivateKey(priv, "fixture")
		if err != nil {
			t.Fatal(err)
		}
		write(name, pem.EncodeToMemory(raw))
		key, _ := ssh.NewPublicKey(pub)
		write(name+".pub", ssh.MarshalAuthorizedKey(key))
		if name == "host" && !wrongHost || name == "client" && wrongHost {
			write("known_hosts", append([]byte("vault.example "), ssh.MarshalAuthorizedKey(key)...))
		}
	}
	data, err := device.Client("vault.example", "fixture", filepath.Join(dir, "client"), filepath.Join(dir, "known_hosts"))
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Servers map[string]struct {
			Command string
			Args    []string
		} `json:"mcpServers"`
	}
	if json.Unmarshal(data, &cfg) != nil {
		t.Fatal("config")
	}
	profile := cfg.Servers["MemoSatchel"]
	pin, err := app.DevicePin(d.ctx, d.dir, id)
	if err != nil {
		t.Fatal(err)
	}
	args := append([]string{"-o", `ProxyCommand="$MS_EXE" -test.run=^TestDevicePeer$`}, profile.Args...)
	cmd := exec.CommandContext(d.ctx, profile.Command, args...)
	cmd.Dir = dir
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Env = []string{"PATH=/usr/bin:/bin", "MS_TEST_DEVICE=peer", "MS_DIR=" + d.dir, "MS_EXE=" + exe, "MS_PIN=" + pin, "MS_ID=" + id}
	client := sdk.NewClient(&sdk.Implementation{Name: "fixture", Version: "1"}, &sdk.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
	session, err := client.Connect(d.ctx, &sdk.CommandTransport{Command: cmd}, nil)
	if wrongHost {
		if err == nil {
			session.Close()
			t.Fatal("accepted wrong host key")
		}
		return nil
	}
	if err != nil {
		t.Fatalf("device session failed: %T", err)
	}
	t.Cleanup(func() { session.Close() })
	return session
}

func TestDeviceHandoff(t *testing.T) {
	if _, err := os.Stat("/usr/bin/ssh"); os.IsNotExist(err) {
		t.Skip("system OpenSSH unavailable")
	}
	d := newDemo(t)
	if err := d.vault.AddConnection("Builder", "Inventory", "both", 0); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	a, b := deviceSession(t, d, "A", false), deviceSession(t, d, "Builder", false)
	submit := func(c *sdk.ClientSession, r device.Request) string {
		t.Helper()
		if _, err := device.Exchange(d.ctx, c, r); err != nil {
			t.Fatal("remote submit")
		}
		items, err := d.vault.Inbox()
		if err != nil || len(items) != 1 || items[0].Text != r.Text {
			t.Fatal("remote inbox")
		}
		return items[0].ID
	}
	query := device.Request{Action: "search", Text: "transfer"}
	recall := func(want string) {
		t.Helper()
		page, err := device.Exchange(d.ctx, b, query)
		items := page.Items
		if err != nil || page.Truncated || want == "" && len(items) != 0 || want != "" && (len(items) != 1 || items[0].Text != want) {
			t.Fatal("unexpected remote disclosure")
		}
	}
	pid := submit(a, device.Request{Action: "submit", Nonce: "initial", Text: "transfer private pricing"})
	recall("")
	id, err := d.vault.Approve(pid, "Builder", "transfer together", 0, false)
	if err != nil {
		t.Fatal(err)
	}
	recall("transfer together")
	pid = submit(b, device.Request{Action: "submit", Nonce: "edit", ID: id, Rev: 1, Text: "transfer revised"})
	recall("transfer together")
	if _, err = d.vault.Approve(pid, "", "", 0, false); err != nil {
		t.Fatal(err)
	}
	recall("")
	if err = d.vault.Share(id, 2, "Builder", "transfer revised", 0, false); err != nil {
		t.Fatal(err)
	}
	recall("transfer revised")
	if err = d.vault.Revoke("Builder"); err != nil {
		t.Fatal(err)
	}
	if _, err := device.Exchange(d.ctx, b, query); err == nil {
		t.Fatal("revoked search succeeded")
	}
	t.Logf("Two encrypted sessions verified proposal, retrieval, update, reapproval and revocation in %s", time.Since(start))
	deviceSession(t, d, "A", true)
}
