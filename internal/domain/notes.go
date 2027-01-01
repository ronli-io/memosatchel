package domain

import (
	"bytes"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const MaxNotesBytes = 1 << 20

// Note carries untrusted export metadata. Its ID and Revision belong to
// the source, never to the destination vault.
type Note struct {
	ID, Updated, Kind, Text string
	Revision                int
}

type Notes struct {
	Items    []Note
	Rejected int
}

// ParseNotes accepts literal, unquoted TSV with one physical line per item.
// An ambiguous source ID invalidates the whole batch, even if one of its
// rows would otherwise be rejected. Errors never contain input values.
func ParseNotes(data []byte) (Notes, error) {
	if len(data) > MaxNotesBytes || !utf8.Valid(data) {
		return Notes{}, ErrInvalid
	}
	header, data, ok := bytes.Cut(data, []byte("\n"))
	if !ok || string(bytes.TrimSuffix(header, []byte("\r"))) != "MemoSatchel-notes-v1" || len(data) == 0 {
		return Notes{}, ErrInvalid
	}
	var notes Notes
	seen := make(map[string]bool)
	for i := 0; len(data) > 0; i++ {
		if i >= 500 {
			return Notes{}, ErrInvalid
		}
		line, rest, terminated := bytes.Cut(data, []byte("\n"))
		data = rest
		if terminated {
			line = bytes.TrimSuffix(line, []byte("\r"))
		}
		fields := bytes.SplitN(line, []byte("\t"), 6)
		id := string(fields[0])
		if id == "" || !ValidKey(id) || Sensitive(id) {
			notes.Rejected++
			continue
		}
		if seen[id] {
			return Notes{}, ErrInvalid
		}
		seen[id] = true
		item, valid := parseNote(id, fields)
		if !valid {
			notes.Rejected++
			continue
		}
		notes.Items = append(notes.Items, item)
	}
	return notes, nil
}

func parseNote(id string, fields [][]byte) (Note, bool) {
	if len(fields) != 5 {
		return Note{}, false
	}
	rev := string(fields[1])
	n, err := strconv.ParseInt(rev, 10, 32)
	if err != nil || n < 1 || strconv.FormatInt(n, 10) != rev {
		return Note{}, false
	}
	updated := string(fields[2])
	date, err := time.Parse(time.RFC3339, updated)
	if err != nil || date.UTC().Format(time.RFC3339) != updated {
		return Note{}, false
	}
	p := Proposal{Kind: string(fields[3]), Text: string(fields[4]), IdempotencyKey: id}
	if p.Validate() != nil || strings.IndexFunc(p.Text, unicode.IsControl) >= 0 {
		return Note{}, false
	}
	return Note{ID: id, Updated: updated, Kind: p.Kind, Text: p.Text, Revision: int(n)}, true
}
