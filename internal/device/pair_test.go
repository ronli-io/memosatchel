package device

import (
	"crypto/ed25519"
	"crypto/rand"
	"golang.org/x/crypto/ssh"
	"strings"
	"testing"
)

func TestPair(t *testing.T) {
	pub, _, _ := ed25519.GenerateKey(rand.Reader)
	pk, _ := ssh.NewPublicKey(pub)
	key := strings.TrimSpace(string(ssh.MarshalAuthorizedKey(pk)))
	pin := strings.Repeat("a", 64)
	const exe = "/Applications/MemoSatchel.app/Contents/Helpers/memosatchel"
	const dir = "/Users/test/Library/Application Support/MemoSatchel/Vault"
	line, err := Pair(exe, dir, "Reader", pin, key+" device")
	want := `restrict,command="'` + exe + `' device-stdio '` + dir + `' Reader ` + pin + `" ` + key
	if err != nil || line != want {
		t.Fatal("unexpected restricted command")
	}
	for _, tc := range [][5]string{
		{exe, dir, "Reader", pin, key + "\n" + key},
		{exe, dir, "Reader", pin, "no-pty " + key},
		{exe, dir, "Reader", pin, "not a public key"},
		{exe, dir, "Reader", pin, "\n# ignored\n" + key},
		{"relative", dir, "Reader", pin, key},
		{exe, dir + "/../../other", "Reader", pin, key},
		{exe, dir + "\n", "Reader", pin, key},
		{exe + "'", dir, "Reader", pin, key},
		{exe, dir, "Reader extra", pin, key},
		{exe, dir, "Reader", "bad", key},
	} {
		if _, e := Pair(tc[0], tc[1], tc[2], tc[3], tc[4]); e == nil {
			t.Fatal("invalid pairing accepted")
		}
	}
}
