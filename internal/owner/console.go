package owner

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func Init(dir string) error {
	if e := os.Mkdir(dir, 0700); e != nil {
		return e
	}
	account := rand.Text()
	if e := os.WriteFile(filepath.Join(dir, "vault.id"), []byte(account), 0600); e != nil {
		return e
	}
	key, e := NewKey(account)
	if e != nil {
		return e
	}
	defer clear(key)
	v := app.New(dir)
	defer v.Lock()
	if e = v.Unlock(key, true); e != nil {
		DeleteKey(account)
		return e
	}
	return nil
}

type console struct {
	vault      *app.Vault
	dir, query string
	preview    []byte
}

// The interactive owner channel never accepts commands over MCP or stdin pipes.
func Serve(dir string) error {
	terminal, e := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if e != nil {
		return e
	}
	defer terminal.Close()
	c := console{vault: app.New(dir), dir: dir}
	stop, e := c.vault.Listen()
	if e != nil {
		return e
	}
	defer stop()
	fmt.Fprintln(terminal, "Locked. Inventory — A proposes, B reads. Type unlock or quit.")
	scanner := bufio.NewScanner(terminal)
	for {
		fmt.Fprint(terminal, "owner> ")
		if !scanner.Scan() {
			return scanner.Err()
		}
		line := scanner.Text()
		if line == "quit" {
			return nil
		}
		s, e := c.command(line)
		if e != nil {
			fmt.Fprintln(terminal, "Denied or unavailable. Check lock, command and revision.")
			continue
		}
		fmt.Fprintln(terminal, s)
	}
}

type clipboard struct{}

func (clipboard) Write(b []byte) (int, error) {
	cmd := exec.Command("/usr/bin/pbcopy")
	cmd.Stdin = bytes.NewReader(b)
	cmd.Env = []string{"LANG=en_US.UTF-8"}
	if e := cmd.Run(); e != nil {
		return 0, e
	}
	return len(b), nil
}

func (c *console) command(line string) (string, error) {
	v := c.vault
	switch line {
	case "unlock":
		id, e := os.ReadFile(filepath.Join(c.dir, "vault.id"))
		if e != nil {
			return "", e
		}
		key, e := LoadKey(string(id))
		if e != nil {
			return "", e
		}
		defer clear(key)
		return "Unlocked", v.Unlock(key, false)
	case "lock":
		v.Lock()
		c.preview = nil
		c.query = ""
		return "Locked", nil
	case "activity":
		return v.Activity()
	case "inbox":
		pending, e := v.Inbox()
		if e != nil {
			return "", e
		}
		var b strings.Builder
		for _, p := range pending {
			fmt.Fprintf(&b, "%s from %s (untrusted) %q\n", p.ID, p.Sender, p.Text)
		}
		return b.String(), nil
	case "revoke B":
		return "Revoked", v.Revoke("B")
	}
	if line == "copy" || strings.HasPrefix(line, "preview ") {
		token, e := os.ReadFile(filepath.Join(c.dir, "B.token"))
		if e != nil {
			return "", e
		}
		if line == "copy" {
			if len(c.preview) == 0 {
				return "", domain.ErrInvalid
			}
			_, e = v.Brief(string(token), c.query, c.preview, clipboard{})
			c.preview = nil
			return "Copied", e
		}
		c.query = strings.TrimPrefix(line, "preview ")
		c.preview, e = v.Brief(string(token), c.query, nil, nil)
		return "For B. Clipboard history may sync. Type copy to copy the following bytes.\n" + string(c.preview), e
	}
	if strings.IndexFunc(line, unicode.IsControl) >= 0 {
		return "", domain.ErrInvalid
	}
	fields := strings.SplitN(line, " ", 4)
	if len(fields) == 2 && fields[0] == "private" {
		return v.Approve(fields[1], "", "", 0, false)
	}
	if len(fields) >= 3 && fields[0] == "approve" {
		return v.Approve(fields[1], "B", strings.Join(fields[2:], " "), 0, false)
	}
	if len(fields) == 4 {
		rev, e := strconv.Atoi(fields[2])
		if e != nil || rev < 1 {
			return "", domain.ErrInvalid
		}
		switch fields[0] {
		case "correct":
			return "Corrected. Grants cleared.", v.Correct(fields[1], rev, fields[3])
		case "share":
			return "Shared with B", v.Share(fields[1], rev, "B", fields[3], 0, false)
		}
	}
	return "", domain.ErrInvalid
}
