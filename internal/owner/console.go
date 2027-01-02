package owner

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func Init(dir string) error { return initialize(dir, nil) }

func initialize(dir string, load func(*app.Vault) error) error {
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
	e = v.CreateEmpty(key)
	if e == nil && load != nil {
		e = load(v)
	}
	if e != nil {
		DeleteKey(account)
		return e
	}
	return nil
}

type console struct {
	vault                 *app.Vault
	dir, query, recipient string
	preview               []byte
	batch                 []app.Decision
	capturePrompt         string
	notes, noteReview     *notePrompt
	undo                  *undoPrompt
	forget                *forgetPrompt
	archive               *archivePrompt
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
	fmt.Fprintln(terminal, "Locked. Type unlock, then home. Type quit to exit.")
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
			fmt.Fprintln(terminal, commandFailure(e))
			continue
		}
		fmt.Fprintln(terminal, s)
	}
}

func commandFailure(err error) string {
	switch {
	case errors.Is(err, app.ErrUnlockFull):
		return "Vault remains locked. Check free space and storage limits, then retry unlock. Keep all vault files intact. See the recovery guide."
	case errors.Is(err, errBackupFull):
		return "Backup failed. Check free space and storage limits for the vault, backup and recovery key. Keep previous backups and retry with new paths."
	case errors.Is(err, errBackupFinalize):
		return "Backup could not be finalized. Keep previous backups. Protect any recovery key left behind and retry with two new paths."
	case errors.Is(err, app.ErrHistory):
		return "Backup or export blocked. Inspect legacy history for unsupported or credential-like revisions. See the recovery guide."
	default:
		return "Denied or unavailable. Check lock, command and revision."
	}
}

type clipboard struct{}

func (clipboard) Write(b []byte) (int, error) {
	if runtime.GOOS != "darwin" {
		return 0, domain.ErrUnavailable
	}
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
	// Any intervening input, including lock or malformed input, cancels consent.
	review, undo := c.noteReview, c.undo
	c.noteReview, c.undo = nil, nil
	archive := c.archive
	c.archive = nil
	forget := c.forget
	c.forget = nil
	pending := c.notes
	c.notes = nil
	id := c.capturePrompt
	c.capturePrompt = ""
	if id != "" && line == "auto "+id+" confirm" {
		if err := v.Auto(id, true); err != nil {
			return "", err
		}
		return "Local automatic capture enabled for " + id, nil
	}
	if line == "remote-preview" || strings.HasPrefix(line, "remote-preview ") {
		c.preview = nil
		c.query, c.recipient = "", ""
	}
	switch line {
	case "archive-confirm":
		return c.confirmArchive(archive)
	case "archive-cancel":
		if archive == nil {
			return "", domain.ErrInvalid
		}
		return "Cancelled. No archive change.", nil
	case "archives":
		return v.Archives()
	case "forget-confirm":
		if forget == nil {
			return "", domain.ErrInvalid
		}
		if err := v.ForgetSuppression(forget.space, forget.source, forget.id); err != nil {
			return "", err
		}
		return "Cleared one deletion marker. A future confirmed import can restore that item.", nil
	case "ingest-confirm":
		return c.commitNotes(pending)
	case "ingest-cancel":
		if pending == nil {
			return "", domain.ErrInvalid
		}
		return "Cancelled. Nothing imported.", nil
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
		c.recipient = ""
		c.batch = nil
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
	case "export":
		return "WARNING. Plaintext includes all private revisions. To proceed type export PLAINTEXT /absolute/file.memosatchel.json", nil
	}
	if line == "copy" || strings.HasPrefix(line, "preview ") {
		if line == "copy" {
			if len(c.preview) == 0 {
				return "", domain.ErrInvalid
			}
			_, e := v.BriefFor(c.recipient, c.query, c.preview, clipboard{})
			c.preview = nil
			return "Copied", e
		}
		return c.local("view B " + strings.TrimPrefix(line, "preview "))
	}
	if strings.IndexFunc(line, unicode.IsControl) >= 0 {
		return "", domain.ErrInvalid
	}
	fields := strings.SplitN(line, " ", 4)
	switch fields[0] {
	case "conflicts", "resolve", "review-notes", "decide-note", "undo", "undo-confirm":
		return c.reviewCommand(fields, review, undo)
	case "archive", "archive-read", "archive-link", "archive-remove":
		return c.archiveCommand(fields)
	case "sync-status":
		if len(fields) != 3 {
			return "", domain.ErrInvalid
		}
		return c.notesStatus(fields[1], fields[2])
	case "forget-suppression":
		if len(fields) != 4 || !v.Unlocked() || !domain.ValidName(fields[1]) || !domain.ValidName(fields[2]) || fields[3] == "" || !domain.ValidKey(fields[3]) || domain.Sensitive(fields[3]) {
			return "", domain.ErrInvalid
		}
		c.forget = &forgetPrompt{fields[1], fields[2], fields[3]}
		return "Allow the selected deleted note to be imported again? Type forget-confirm next to clear only its deletion marker.", nil
	case "ingest":
		if len(fields) != 4 {
			return "", domain.ErrInvalid
		}
		return c.previewNotes(fields[1], fields[2], fields[3])
	case "delete":
		c.batch = nil
		c.preview = nil
		c.query = ""
		c.recipient = ""
	case "activity":
		if len(fields) != 2 {
			return "", domain.ErrInvalid
		}
		n, err := strconv.Atoi(fields[1])
		if err != nil {
			return "", domain.ErrInvalid
		}
		return v.ActivityPage(n)
	case "backup":
		message, err := c.save(fields)
		if err != nil {
			return "", backupFailure(err)
		}
		return message, nil
	case "export":
		return c.save(fields)
	case "stage", "amend", "discard", "approve-batch":
		return c.review(line)
	}
	if len(fields) == 2 && fields[0] == "private" {
		return v.Approve(fields[1], "", "", 0, false)
	}
	if len(fields) >= 3 && fields[0] == "approve" {
		return v.Approve(fields[1], "B", strings.Join(fields[2:], " "), 0, false)
	}
	if len(fields) == 4 && (fields[0] == "correct" || fields[0] == "share") {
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
	return c.local(line)
}
