package owner

import (
	"fmt"
	"strings"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

func (c *console) review(line string) (string, error) {
	if line == "discard" {
		c.batch = nil
		return "Preview cleared", nil
	}
	if line == "approve-batch" {
		ids, e := c.vault.ApproveBatch(c.batch)
		if e != nil {
			return "", e
		}
		c.batch = nil
		return strings.Join(ids, "\n"), nil
	}
	a := strings.SplitN(line, " ", 5)
	if len(a) < 3 || (a[0] != "stage" && a[0] != "amend") {
		return "", domain.ErrInvalid
	}
	pending, e := c.vault.Inbox()
	if e != nil {
		return "", e
	}
	for _, p := range pending {
		if p.ID != a[1] {
			continue
		}
		index := -1
		for i, d := range c.batch {
			if d.ProposalID == p.ID {
				index = i
			}
		}
		d := app.Decision{ProposalID: p.ID}
		if a[0] == "amend" {
			if index < 0 {
				return "", domain.ErrInvalid
			}
			d = c.batch[index]
			d.Edit = strings.Join(a[2:], " ")
			if strings.TrimSpace(d.Edit) == "" {
				return "", domain.ErrInvalid
			}
		} else if a[2] == "-" && len(a) == 3 {
			// Explicit private approval.
		} else {
			if len(a) != 5 || !domain.ValidName(a[2]) || strings.TrimSpace(a[4]) == "" {
				return "", domain.ErrInvalid
			}
			d.To = a[2]
			d.Expires, e = expiry(a[3])
			if e != nil {
				return "", e
			}
			d.Text = a[4]
		}
		if index < 0 {
			c.batch = append(c.batch, d)
		} else {
			c.batch[index] = d
		}
		body := p.Text
		if d.Edit != "" {
			body = d.Edit
		}
		return fmt.Sprintf("From %s in %s · %s · target %q rev %d\n- %q\n+ %q\nPrivate %q | To %q until %d · %q\n%d staged. Type approve-batch or discard.", p.Sender, p.Space, p.Kind, p.Target, p.Rev, p.Previous, p.Text, body, d.To, d.Expires, d.Text, len(c.batch)), nil
	}
	return "", domain.ErrDenied
}
