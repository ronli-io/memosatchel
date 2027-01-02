// The native owner console calls this adapter in process. It is not a server.
// No owner request is accepted from argv, stdin, files, URLs or MCP.
package main

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/device"
	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/owner"
)

type session struct {
	vault     *app.Vault
	dir       string
	stop      func()
	temporary bool
}

type request struct {
	Device                         device.Request
	Helper                         string
	Op, ID, Space, Text, To, Scope string
	Rev, Offset                    int
}

type reply struct {
	Results *device.Result   `json:",omitempty"`
	Page    *app.DesktopPage `json:",omitempty"`
	Inbox   []app.Pending    `json:",omitempty"`
	Text    string           `json:",omitempty"`
	Error   string           `json:",omitempty"`
}

func (s *session) close() error {
	if s.stop != nil {
		s.stop()
	}
	if s.vault != nil {
		s.vault.Lock()
	}
	var err error
	if s.temporary {
		err = os.RemoveAll(s.dir)
	}
	*s = session{}
	return err
}

func savedPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(home) {
		return "", domain.ErrUnavailable
	}
	return filepath.Join(home, "Library", "Application Support", "MemoSatchel", "Vault"), nil
}

func (s *session) open(op string) (err error) {
	if s.vault != nil {
		return domain.ErrConflict
	}
	defer func() {
		if err != nil {
			s.close()
		}
	}()
	if op == "demo" {
		s.dir, err = os.MkdirTemp("", "memosatchel-demo-")
		if err != nil {
			return err
		}
		s.temporary = true
		s.vault = app.New(s.dir)
		return s.populate()
	}
	s.dir, err = savedPath()
	if err != nil {
		return err
	}
	if op == "create" {
		if err = os.MkdirAll(filepath.Dir(s.dir), 0700); err != nil {
			return err
		}
		if err = owner.Init(s.dir); err != nil {
			return err
		}
	}
	return s.attach(owner.LoadKey)
}

func (s *session) attach(load func(string) ([]byte, error)) error {
	var err error
	s.vault = app.New(s.dir)
	s.stop, err = s.vault.Listen()
	if err != nil {
		return err
	}
	account, err := os.ReadFile(filepath.Join(s.dir, "vault.id"))
	if err != nil {
		return err
	}
	key, err := load(string(account))
	if err != nil {
		return err
	}
	defer clear(key)
	return s.vault.Unlock(key, false)
}

// The practice vault has no listener, no persistent key and only synthetic examples.
func (s *session) populate() error {
	v := s.vault
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	if err := v.CreateEmpty(key); err != nil {
		return err
	}
	if err := v.AddConnection("Builder", "Inventory", "read", 0); err != nil {
		return err
	}
	if err := v.AddConnection("Planner", "Inventory", "propose", 0); err != nil {
		return err
	}
	if _, err := v.AddRecord("Inventory", "decision", "", "Update both warehouses together. Keep supplier pricing private.", 0); err != nil {
		return err
	}
	token, err := os.ReadFile(filepath.Join(s.dir, "Planner.token"))
	if err != nil {
		return err
	}
	defer clear(token)
	_, err = v.Propose(string(token), domain.Proposal{Kind: "decision", Text: "Confirm the stock count before each transfer.", IdempotencyKey: "sample"})
	return err
}

func (s *session) run(r request) (out reply, err error) {
	switch r.Op {
	case "demo", "create", "unlock":
		return out, s.open(r.Op)
	case "lock":
		return out, s.close()
	case "status":
		path, e := savedPath()
		if e != nil {
			return out, e
		}
		if _, e = os.Lstat(path); os.IsNotExist(e) {
			out.Text = "new"
		} else if e != nil {
			return out, e
		}
		return out, nil
	}
	v := s.vault
	if v == nil || !v.Unlocked() {
		return out, domain.ErrLocked
	}
	switch r.Op {
	case "pair":
		if s.temporary {
			return out, domain.ErrDenied
		}
		pin, e := app.DevicePin(context.Background(), s.dir, r.To)
		if e != nil {
			return out, e
		}
		out.Text, err = device.Pair(r.Helper, s.dir, r.To, pin, r.Text)
	case "list":
		page, e := v.Desktop(r.Text, r.Offset)
		if e != nil {
			return out, e
		}
		out.Page = &page
		if !s.temporary {
			out.Text = s.dir
		}
	case "inbox":
		out.Inbox, err = v.Inbox()
	case "activity":
		out.Text, err = v.ActivityPage(r.Offset)
	case "approve":
		_, err = v.Approve(r.ID, "", "", 0, false)
	case "reject":
		err = v.Reject(r.ID)
	case "space":
		err = v.CreateSpace(r.Space)
	case "connect":
		err = v.AddConnection(r.To, r.Space, r.Scope, 0)
	case "revoke":
		err = v.Revoke(r.To)
	case "add":
		_, err = v.AddRecord(r.Space, "fact", "", r.Text, 0)
	case "edit":
		err = v.Correct(r.ID, r.Rev, r.Text)
	case "delete":
		err = v.Delete(r.ID, r.Rev)
	case "share":
		// Keep invisible formatting out of the native confirmation view.
		if strings.IndexFunc(r.Text, func(c rune) bool { return !unicode.IsPrint(c) }) >= 0 {
			return out, domain.ErrInvalid
		}
		err = v.Share(r.ID, r.Rev, r.To, r.Text, 0, false)
	case "withdraw":
		err = v.Unshare(r.ID, r.To)
	case "view":
		b, e := v.BriefFor(r.To, r.Text, nil, nil)
		if e != nil {
			return out, e
		}
		out.Text = string(b)
	default:
		err = domain.ErrInvalid
	}
	return out, err
}
