package owner

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
)

type undoPrompt struct {
	id  string
	rev int
}

func (c *console) reviewCommand(f []string, review *notePrompt, undo *undoPrompt) (string, error) {
	v := c.vault
	if !v.Unlocked() {
		return "", domain.ErrLocked
	}
	c.preview, c.batch = nil, nil
	c.query, c.recipient = "", ""
	var out strings.Builder
	switch f[0] {
	case "conflicts":
		offset := 0
		if len(f) == 2 {
			n, e := strconv.Atoi(f[1])
			if e != nil {
				return "", domain.ErrInvalid
			}
			offset = n
		} else if len(f) != 1 {
			return "", domain.ErrInvalid
		}
		rows, e := v.Conflicts(offset)
		if e != nil {
			return "", e
		}
		if len(rows) == 0 {
			return "No pending targeted edits on this page.", nil
		}
		for _, r := range rows {
			fmt.Fprintf(&out, "Record %q in %q key=%q current=%d from %q at %q %q\nProposal %q from %q (untrusted) base=%d stale=%t kind=%q %q\n", r.Target, r.Space, r.Key, r.Current, r.Source, r.Updated, r.Previous, r.ID, r.Sender, r.Rev, r.Rev != r.Current, r.Kind, r.Text)
		}
		out.WriteString("Use resolve PROPOSAL accept, reject or edit TEXT. Changes clear grants.")
		if len(rows) == 20 {
			fmt.Fprintf(&out, " Next page before decisions: conflicts %d", offset+20)
		}
		return out.String(), nil
	case "review-notes":
		if len(f) != 4 {
			return "", domain.ErrInvalid
		}
		data, e := readNotes(f[3])
		if e != nil {
			return "", e
		}
		defer clear(data)
		plan, rows, e := v.ReviewNotes(f[1], f[2], data)
		if e != nil {
			return "", e
		}
		if len(rows) == 0 {
			return "No unresolved note conflicts.", nil
		}
		for i, r := range rows {
			fmt.Fprintf(&out, "%d. Record %q rev=%d %q from %q at %q %q\nIncoming (untrusted) %q rev=%d %q at %q %q\n", i+1, r.Record, r.Revision, r.Kind, r.Source, r.Updated, r.Current, f[2], r.IncomingRevision, r.IncomingKind, r.IncomingDate, r.Incoming)
		}
		c.noteReview = &notePrompt{f[3], plan}
		out.WriteString("Next type decide-note INDEX accept, reject or edit TEXT. Changes clear grants and leave the checkpoint unchanged.")
		return out.String(), nil
	case "decide-note", "resolve":
		if len(f) < 3 || (len(f) == 4) != (f[2] == "edit") {
			return "", domain.ErrInvalid
		}
		var edit string
		if len(f) == 4 {
			edit = f[3]
		}
		if f[0] == "resolve" {
			_, e := v.Resolve(f[1], f[2], edit)
			if e != nil {
				return "", e
			}
			return "Recorded proposal decision.", nil
		}
		index, e := strconv.Atoi(f[1])
		if e != nil || review == nil {
			return "", domain.ErrInvalid
		}
		data, e := readNotes(review.path)
		if e != nil {
			return "", e
		}
		defer clear(data)
		if e = v.DecideNote(review.preview, data, index, f[2], edit); e != nil {
			return "", e
		}
		return "Recorded note decision. Review again for remaining conflicts.", nil
	case "undo":
		if len(f) != 3 {
			return "", domain.ErrInvalid
		}
		rev, e := strconv.Atoi(f[2])
		if e != nil {
			return "", domain.ErrInvalid
		}
		s, e := v.PreviewUndo(f[1], rev)
		if e == nil {
			c.undo = &undoPrompt{f[1], rev}
		}
		return s, e
	case "undo-confirm":
		if len(f) != 1 || undo == nil {
			return "", domain.ErrDenied
		}
		if e := v.Undo(undo.id, undo.rev); e != nil {
			return "", e
		}
		return "Created a new private revision.", nil
	}
	return "", domain.ErrInvalid
}
