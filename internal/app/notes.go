package app

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// NotesPreview retains no file text. Restrict confirmation to this unlock,
// exact file bytes, destination and the same per-row decisions.
type NotesPreview struct {
	New, Rejected, Duplicates, Conflicts, Suppressed int
	First, Last                                      string
	space, source                                    string
	session                                          *sql.DB
	file, decisions                                  [32]byte
}

func noteRef(space, source, id string) [32]byte {
	return sha256.Sum256([]byte(space + "\x00" + source + "\x00" + id))
}

func (v *Vault) PreviewNotes(space, source string, data []byte) (NotesPreview, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var p NotesPreview
	err := v.transaction(func(tx *sql.Tx) error {
		var e error
		p, _, e = v.planNotes(tx, space, source, data)
		return e
	})
	if err != nil {
		return NotesPreview{}, err
	}
	return p, nil
}

func (v *Vault) planNotes(tx *sql.Tx, space, source string, data []byte) (NotesPreview, []domain.Note, error) {
	var p NotesPreview
	var exists bool
	if !domain.ValidName(space) || !domain.ValidName(source) || tx.QueryRow("select exists(select 1 from spaces where name=?)", space).Scan(&exists) != nil || !exists {
		return p, nil, domain.ErrInvalid
	}
	batch, err := domain.ParseNotes(data)
	if err != nil {
		return p, nil, err
	}
	p = NotesPreview{space: space, source: source, session: v.db, file: sha256.Sum256(data), Rejected: batch.Rejected}
	var fresh []domain.Note
	var decisions []byte
	for _, item := range batch.Items {
		if p.First == "" || item.Updated < p.First {
			p.First = item.Updated
		}
		if item.Updated > p.Last {
			p.Last = item.Updated
		}
		ref := noteRef(space, source, item.ID)
		var deleted bool
		var same sql.NullBool
		err := tx.QueryRow(`select s.record_id is null,
 s.revision=? and r.kind=? and h.updated=? and h.body=?
 from note_sources s left join records r on s.record_id=r.id
 left join revisions h on h.id=r.id and h.rev=1 where s.ref=?`,
			item.Revision, item.Kind, item.Updated, item.Text, ref[:]).Scan(&deleted, &same)
		switch {
		case err == sql.ErrNoRows:
			fresh = append(fresh, item)
			decisions = append(decisions, 'n')
		case err != nil:
			return NotesPreview{}, nil, err
		case deleted:
			p.Suppressed++
			decisions = append(decisions, 's')
		case same.Valid && same.Bool:
			p.Duplicates++
			decisions = append(decisions, 'd')
		default:
			p.Conflicts++
			decisions = append(decisions, 'c')
		}
	}
	p.New = len(fresh)
	p.decisions = sha256.Sum256(decisions)
	return p, fresh, nil
}

func (v *Vault) CommitNotes(preview NotesPreview, data []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		if preview.session != v.db || preview.New == 0 {
			return domain.ErrConflict
		}
		actual, items, err := v.planNotes(tx, preview.space, preview.source, data)
		if err != nil {
			return err
		}
		if actual != preview {
			return domain.ErrConflict
		}
		for _, item := range items {
			id := rand.Text()
			if err = v.add(tx, id, preview.space, item.Kind, "", item.Text, "historical", 0); err != nil {
				return err
			}
			if _, err = tx.Exec("update revisions set updated=? where id=? and rev=1", item.Updated, id); err != nil {
				return err
			}
			ref := noteRef(preview.space, preview.source, item.ID)
			if _, err = tx.Exec("insert into note_sources(ref,revision,record_id) values(?,?,?)", ref[:], item.Revision, id); err != nil {
				return err
			}
		}
		return v.audit(tx, "owner", "ingest", "private", "")
	})
}
