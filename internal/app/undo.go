package app

import (
	"database/sql"
	"fmt"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Undo copies the previous text into a new private owner revision.
// Neither sharing decisions nor evidence links follow the copied text.
func (v *Vault) Undo(id string, expected int) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		if expected < 2 {
			return domain.ErrInvalid
		}
		var kind, body string
		var expires int64
		err := tx.QueryRow(`select r.kind, r.expires, h.body from records r
			join revisions h on h.id=r.id and h.rev=r.current-1
			where r.id=? and r.current=?`, id, expected).Scan(&kind, &expires, &body)
		if err == sql.ErrNoRows {
			return domain.ErrConflict
		}
		if err != nil {
			return err
		}
		if expires != 0 && expires <= v.clock().Unix() {
			return domain.ErrDenied
		}
		if !validBody(kind, body) {
			return domain.ErrInvalid
		}
		if err = v.correct(tx, id, expected, body, "owner"); err != nil {
			return err
		}
		if _, err = tx.Exec(`insert into unsupported(record_id,rev)
 select ?,? where exists(select 1 from unsupported where record_id=? and rev=?)
 or exists(select 1 from archive_links where record_id=? and rev=?)`, id, expected+1, id, expected-1, id, expected-1); err != nil {
			return err
		}
		return v.audit(tx, "owner", "undo", "done", fmt.Sprintf("%s@%d", id, expected+1))
	})
}

func (v *Vault) PreviewUndo(id string, expected int) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var current, previous, kind string
	err := v.write(func(tx *sql.Tx) error {
		if expected < 2 {
			return domain.ErrInvalid
		}
		e := tx.QueryRow(`select r.kind,c.body,p.body from records r join revisions c on c.id=r.id and c.rev=r.current
 join revisions p on p.id=r.id and p.rev=r.current-1 where r.id=? and r.current=? and (r.expires=0 or r.expires>?)`, id, expected, v.clock().Unix()).Scan(&kind, &current, &previous)
		if e != nil || !validBody(kind, previous) || !validBody(kind, current) {
			return domain.ErrDenied
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Record %q current %d %q\nRestore %d %q as a new private revision? All grants will be cleared. Type undo-confirm next.", id, expected, current, expected-1, previous), nil
}
