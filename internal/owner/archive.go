package owner

import (
	"fmt"
	"strconv"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

type archivePrompt struct {
	plan          *app.ArchivePlan
	command, path string
}

func (c *console) archiveCommand(fields []string) (string, error) {
	c.preview = nil
	c.query, c.recipient = "", ""
	if !c.vault.Unlocked() {
		return "", domain.ErrLocked
	}
	prompt := &archivePrompt{command: fields[0]}
	var err error
	switch fields[0] {
	case "archive":
		if len(fields) != 4 {
			return "", domain.ErrInvalid
		}
		expires, e := expiry(fields[2])
		if e != nil {
			return "", e
		}
		prompt.path = fields[3]
		data, e := readPrivateFile(prompt.path, ".mstranscript", domain.MaxArchiveBytes)
		if e != nil {
			return "", e
		}
		defer clear(data)
		prompt.plan, err = c.vault.PreviewArchive(fields[1], expires, data)
	case "archive-read":
		if len(fields) != 2 {
			return "", domain.ErrInvalid
		}
		prompt.plan, err = c.vault.PlanArchive(fields[1], "read")
	case "archive-remove":
		if len(fields) != 3 || fields[2] != "keep" && fields[2] != "delete" {
			return "", domain.ErrInvalid
		}
		prompt.plan, err = c.vault.PlanArchive(fields[1], fields[2])
	case "archive-link":
		if len(fields) != 4 {
			return "", domain.ErrInvalid
		}
		rev, e := strconv.Atoi(fields[3])
		if e != nil || rev < 1 {
			return "", domain.ErrInvalid
		}
		if e = c.vault.LinkArchive(fields[1], fields[2], rev); e != nil {
			return "", e
		}
		return "Linked evidence to this revision. No permissions granted.", nil
	default:
		return "", domain.ErrInvalid
	}
	if err != nil {
		return "", err
	}
	c.archive = prompt
	return prompt.plan.Summary() + "\nType archive-confirm next to proceed or archive-cancel.", nil
}

func (c *console) confirmArchive(prompt *archivePrompt) (string, error) {
	if prompt == nil || !c.vault.Unlocked() {
		return "", domain.ErrDenied
	}
	var data []byte
	if prompt.path != "" {
		var e error
		data, e = readPrivateFile(prompt.path, ".mstranscript", domain.MaxArchiveBytes)
		if e != nil {
			return "", e
		}
		defer clear(data)
	}
	result, e := c.vault.ConfirmArchive(prompt.plan, data)
	if e != nil {
		return "", e
	}
	switch prompt.command {
	case "archive":
		return "Saved private archive " + result, nil
	case "archive-read":
		return fmt.Sprintf("Untrusted transcript %q", result), nil
	default:
		return "Removed archive.", nil
	}
}
