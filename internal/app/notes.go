package app

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"fmt"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// NotesPreview retains no file text. Restrict confirmation to this unlock,
// exact file bytes, destination and the same per-row decisions.
type NotesPreview struct {
	New, Rejected, Duplicates, Conflicts, Suppressed   int
	Update, Stale, Gaps, Missing, Generation, Resolved int
	First, Last                                        string
	space, source                                      string
	session                                            *sql.DB
	file, decisions                                    [32]byte
}

func (p NotesPreview) skipped() int {
	return p.Rejected + p.Conflicts + p.Stale + p.Gaps + p.Suppressed
}

func (p NotesPreview) Rows() int { return p.New + p.Update + p.Duplicates + p.Resolved + p.skipped() }

func noteRef(space, source, id string) [32]byte {
	return sha256.Sum256([]byte(space + "\x00" + source + "\x00" + id))
}

func (v *Vault) PreviewNotes(space, source string, data []byte) (NotesPreview, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var p NotesPreview
	err := v.transaction(func(tx *sql.Tx) error {
		var e error
		p, _, e = v.planNotes(tx, space, source, data, nil)
		return e
	})
	if err != nil {
		return NotesPreview{}, err
	}
	return p, nil
}

func (v *Vault) planNotes(tx *sql.Tx, space, source string, data []byte, review *[]noteChange) (NotesPreview, []noteChange, error) {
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
	stream := noteRef(space, source, "")
	checkpoint, err := loadCheckpoint(tx, stream)
	if err != nil {
		return NotesPreview{}, nil, err
	}
	p.Generation = checkpoint.Generation
	if err = tx.QueryRow("select count(*) from note_sources where stream=? and record_id is not null", stream[:]).Scan(&p.Missing); err != nil {
		return NotesPreview{}, nil, err
	}
	var changes []noteChange
	var decisions []byte
	for _, item := range batch.Items {
		if p.First == "" || item.Updated < p.First {
			p.First = item.Updated
		}
		if item.Updated > p.Last {
			p.Last = item.Updated
		}
		change := noteChange{note: item, ref: noteRef(space, source, item.ID)}
		var state domain.NoteState
		var tracked bool
		err = tx.QueryRow(`select s.revision,s.local_rev,coalesce(r.current,0),s.record_id is null,
 coalesce(r.kind=? and r.space=?,0),coalesce(h.updated=? and h.body=?,0),
 coalesce(s.record_id,''),s.stream is not null
 from note_sources s left join records r on s.record_id=r.id
 left join revisions h on h.id=r.id and h.rev=s.local_rev where s.ref=?`,
			item.Kind, space, item.Updated, item.Text, change.ref[:]).Scan(&state.Revision, &state.LocalRevision, &state.Current, &state.Deleted, &state.SameKind, &state.SamePayload, &change.id, &tracked)
		if err == sql.ErrNoRows {
			p.New++
			changes = append(changes, change)
			decisions = append(decisions, 'n')
			continue
		}
		if err != nil {
			return NotesPreview{}, nil, err
		}
		if tracked && !state.Deleted {
			p.Missing--
		}
		action := state.Classify(item.Revision)
		if action == domain.NoteConflict && !state.Deleted {
			change.current = state.Current
			digest := noteFingerprint(item)
			var resolved bool
			if err := tx.QueryRow("select exists(select 1 from note_decisions where record_id=? and fingerprint=?)", change.id, digest[:]).Scan(&resolved); err != nil {
				return NotesPreview{}, nil, err
			}
			if resolved {
				p.Resolved++
				decisions = append(decisions, 'r')
				continue
			}
			if review != nil {
				*review = append(*review, change)
			}
			// A correction can leave the row classified as a conflict but change
			// the evidence shown to the owner. Bind that revision to confirmation.
			decisions = fmt.Appendf(decisions, "/%s/%d/", change.id, change.current)
		}
		decisions = append(decisions, byte(len(action)))
		decisions = append(decisions, action...)
		switch action {
		case domain.NoteDuplicate:
			p.Duplicates++
		case domain.NoteUpdate:
			p.Update++
			change.current = state.Current
			changes = append(changes, change)
		case domain.NoteStale:
			p.Stale++
		case domain.NoteGap:
			p.Gaps++
		case domain.NoteSuppressed:
			p.Suppressed++
		default:
			p.Conflicts++
		}
	}
	p.decisions = sha256.Sum256(decisions)
	return p, changes, nil
}

type noteChange struct {
	note    domain.Note
	ref     [32]byte
	id      string
	current int
}

func (v *Vault) applyNote(tx *sql.Tx, p NotesPreview, change noteChange, stream [32]byte) error {
	item, id := change.note, change.id
	if change.current == 0 {
		id = rand.Text()
		if err := v.add(tx, id, p.space, item.Kind, "", item.Text, "historical", 0); err != nil {
			return err
		}
		if _, err := tx.Exec("insert into note_sources(ref,revision,record_id,stream) values(?,?,?,?)", change.ref[:], item.Revision, id, stream[:]); err != nil {
			return err
		}
	} else {
		// Reuse correction to invalidate every disclosure and search posting.
		if err := v.correct(tx, id, change.current, item.Text, "historical"); err != nil {
			return err
		}
		if _, err := tx.Exec("update note_sources set revision=?,local_rev=?,stream=? where ref=?", item.Revision, change.current+1, stream[:], change.ref[:]); err != nil {
			return err
		}
	}
	_, err := tx.Exec("update revisions set updated=? where id=? and rev=?", item.Updated, id, change.current+1)
	return err
}

func (v *Vault) CommitNotes(preview NotesPreview, data []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		if preview.session != v.db || preview.New+preview.Update == 0 {
			return domain.ErrConflict
		}
		actual, items, err := v.planNotes(tx, preview.space, preview.source, data, nil)
		if err != nil {
			return err
		}
		if actual != preview {
			return domain.ErrConflict
		}
		stream := noteRef(actual.space, actual.source, "")
		for _, change := range items {
			if err = v.applyNote(tx, actual, change, stream); err != nil {
				return err
			}
		}
		if _, err = tx.Exec(`insert into note_checkpoints(stream,generation,committed,added,updated,skipped,missing)
 values(?,?,?,?,?,?,?) on conflict(stream) do update set generation=excluded.generation,
 committed=excluded.committed,added=excluded.added,updated=excluded.updated,
 skipped=excluded.skipped,missing=excluded.missing`, stream[:], actual.Generation+1, v.clock().Unix(), actual.New, actual.Update, actual.skipped(), actual.Missing); err != nil {
			return err
		}
		return v.audit(tx, "owner", "ingest", "private", "")
	})
}
