package app

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/ronli-io/memosatchel/internal/domain"
)

type EditEvidence struct {
	Pending
	Current              int
	Key, Source, Updated string
}

// Conflicts includes stale alternatives so the owner can explicitly reject
// them. Approval separately rechecks live grants and sender permissions.
func (v *Vault) Conflicts(offset int) ([]EditEvidence, error) {
	if offset < 0 {
		return nil, domain.ErrInvalid
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	var out []EditEvidence
	err := v.write(func(tx *sql.Tx) error {
		rows, e := tx.Query(`select p.id,p.sender,p.payload,r.space,coalesce(r.fact_key,''),r.current,h.body,h.source,h.updated
 from proposals p join records r on p.record_id=r.id join revisions h on h.id=r.id and h.rev=r.current
 where p.state='pending' order by r.space,r.id,p.rowid limit 20 offset ?`, offset)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var s EditEvidence
			var raw string
			if e = rows.Scan(&s.ID, &s.Sender, &raw, &s.Space, &s.Key, &s.Current, &s.Previous, &s.Source, &s.Updated); e != nil {
				return e
			}
			var input domain.Proposal
			if json.Unmarshal([]byte(raw), &input) != nil || input.TargetID == "" {
				return domain.ErrInvalid
			}
			s.Text, s.Target, s.Rev, s.Kind = input.Text, input.TargetID, input.ExpectedRevision, input.Kind
			out = append(out, s)
		}
		return rows.Err()
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func validResolution(action, edit string) bool {
	switch action {
	case "accept", "reject":
		return edit == ""
	case "edit":
		return validBody("fact", edit)
	}
	return false
}

func (v *Vault) Resolve(pid, action, edit string) (string, error) {
	if !validResolution(action, edit) {
		return "", domain.ErrInvalid
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	var id string
	err := v.write(func(tx *sql.Tx) error {
		if e := tx.QueryRow("select record_id from proposals where id=? and state='pending' and record_id<>''", pid).Scan(&id); e != nil {
			return domain.ErrConflict
		}
		if action == "reject" {
			return v.reject(tx, pid)
		}
		_, e := v.approve(tx, Decision{ProposalID: pid, Edit: edit})
		return e
	})
	if err != nil {
		return "", err
	}
	return id, nil
}

// Keep only the identity of an explicitly reviewed variant. The input file
// remains the source for unresolved evidence. No rejected text is staged.
func noteFingerprint(n domain.Note) [32]byte {
	data, _ := json.Marshal(n)
	return sha256.Sum256(data)
}

type NoteEvidence struct {
	Record, Current, Incoming, Kind, IncomingKind, Source, Updated, IncomingDate string
	Revision, IncomingRevision                                                   int
}

func (v *Vault) ReviewNotes(space, source string, data []byte) (NotesPreview, []NoteEvidence, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var preview NotesPreview
	var rows []NoteEvidence
	err := v.transaction(func(tx *sql.Tx) error {
		var candidates []noteChange
		var e error
		preview, _, e = v.planNotes(tx, space, source, data, &candidates)
		if e != nil {
			return e
		}
		for _, c := range candidates[:min(20, len(candidates))] {
			row := NoteEvidence{Record: c.id, Revision: c.current, Incoming: c.note.Text, IncomingRevision: c.note.Revision, IncomingKind: c.note.Kind, IncomingDate: c.note.Updated}
			if e = tx.QueryRow(`select r.kind,h.body,h.source,h.updated from records r join revisions h on h.id=r.id and h.rev=r.current where r.id=? and r.space=?`, c.id, space).Scan(&row.Kind, &row.Current, &row.Source, &row.Updated); e != nil {
				return e
			}
			rows = append(rows, row)
		}
		return nil
	})
	if err != nil {
		return NotesPreview{}, nil, err
	}
	return preview, rows, nil
}

// DecideNote is an owner correction, not a change to the source cursor.
// A source can never use a rejected or edited variant to bypass review.
func (v *Vault) DecideNote(plan NotesPreview, data []byte, index int, action, edit string) error {
	if index < 1 || index > 20 || !validResolution(action, edit) {
		return domain.ErrInvalid
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		if plan.session != v.db {
			return domain.ErrConflict
		}
		var candidates []noteChange
		actual, _, e := v.planNotes(tx, plan.space, plan.source, data, &candidates)
		if e != nil {
			return e
		}
		if actual != plan || index > len(candidates) {
			return domain.ErrConflict
		}
		c := candidates[index-1]
		if action != "reject" {
			var kind string
			var expires int64
			if e = tx.QueryRow("select kind,expires from records where id=? and space=?", c.id, plan.space).Scan(&kind, &expires); e != nil || expires != 0 && expires <= v.clock().Unix() {
				return domain.ErrDenied
			}
			if action == "accept" {
				if kind != c.note.Kind {
					return domain.ErrConflict
				}
				edit = c.note.Text
			}
			if e = v.correct(tx, c.id, c.current, edit, "owner"); e != nil {
				return e
			}
		}
		digest := noteFingerprint(c.note)
		if _, e = tx.Exec("insert into note_decisions(record_id,fingerprint) values(?,?)", c.id, digest[:]); e != nil {
			return e
		}
		return v.audit(tx, "owner", "note-review", action, fmt.Sprintf("%s@%d", c.id, c.current))
	})
}
