package app

import (
	"database/sql"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// NotesCheckpoint reports only the latest successful write for one source.
type NotesCheckpoint struct {
	Generation, Added, Updated, Skipped, Missing int
	Committed                                    int64
}

func loadCheckpoint(tx *sql.Tx, stream [32]byte) (NotesCheckpoint, error) {
	var c NotesCheckpoint
	err := tx.QueryRow("select generation,committed,added,updated,skipped,missing from note_checkpoints where stream=?", stream[:]).Scan(&c.Generation, &c.Committed, &c.Added, &c.Updated, &c.Skipped, &c.Missing)
	if err == sql.ErrNoRows {
		return NotesCheckpoint{}, nil
	}
	return c, err
}

func (v *Vault) NotesStatus(space, source string) (NotesCheckpoint, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var c NotesCheckpoint
	err := v.transaction(func(tx *sql.Tx) error {
		if !domain.ValidName(space) || !domain.ValidName(source) {
			return domain.ErrInvalid
		}
		var err error
		c, err = loadCheckpoint(tx, noteRef(space, source, ""))
		return err
	})
	return c, err
}

// ForgetSuppression removes a single tombstone. Live mappings cannot be reset.
func (v *Vault) ForgetSuppression(space, source, id string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		if !domain.ValidName(space) || !domain.ValidName(source) || id == "" || !domain.ValidKey(id) || domain.Sensitive(id) {
			return domain.ErrInvalid
		}
		ref := noteRef(space, source, id)
		r, err := tx.Exec("delete from note_sources where ref=? and record_id is null", ref[:])
		if err != nil {
			return err
		}
		if n, e := r.RowsAffected(); e != nil || n != 1 {
			return domain.ErrDenied
		}
		return v.audit(tx, "owner", "suppression", "cleared", "")
	})
}
