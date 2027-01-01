package app

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func validBody(kind, text string) bool {
	return (domain.Proposal{Kind: kind, Text: text, IdempotencyKey: "owner"}).Validate() == nil
}

func (v *Vault) AddRecord(space, kind, key, body string, expires int64) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	id := rand.Text()
	err := v.write(func(tx *sql.Tx) error { return v.add(tx, id, space, kind, key, body, "owner", expires) })
	if err != nil {
		return "", err
	}
	return id, nil
}

func (v *Vault) insert(tx *sql.Tx, id, space, body string) error {
	return v.add(tx, id, space, "fact", "", body, "owner", 0)
}

func (v *Vault) add(tx *sql.Tx, id, space, kind, key, body, source string, expires int64) error {
	if !validBody(kind, body) || !domain.ValidKey(key) || (expires != 0 && expires <= v.clock().Unix()) {
		return domain.ErrInvalid
	}
	var known, duplicate bool
	if err := tx.QueryRow("select exists(select 1 from spaces where name=?),exists(select 1 from records where space=? and fact_key=? and fact_key<>'')", space, space, key).Scan(&known, &duplicate); err != nil {
		return err
	}
	if !known {
		return domain.ErrInvalid
	}
	if duplicate {
		return domain.ErrConflict
	}
	if _, err := tx.Exec("insert into records values(?,?,1,?,?,?)", id, space, kind, key, expires); err != nil {
		return err
	}
	return v.revision(tx, id, 1, body, source)
}

func (v *Vault) revision(tx *sql.Tx, id string, rev int, body, source string) error {
	_, e := tx.Exec("insert into revisions values(?,?,?,?,?)", id, rev, body, v.clock().UTC().Format(time.RFC3339), source)
	return e
}

func (v *Vault) Correct(id string, rev int, body string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error { return v.correct(tx, id, rev, body, "owner") })
}

func (v *Vault) correct(tx *sql.Tx, id string, rev int, body, source string) error {
	if !validBody("fact", body) {
		return domain.ErrInvalid
	}
	r, e := tx.Exec("update records set current=current+1 where id=? and current=?", id, rev)
	if e != nil {
		return e
	}
	if n, _ := r.RowsAffected(); n != 1 {
		return domain.ErrConflict
	}
	if e = v.revision(tx, id, rev+1, body, source); e != nil {
		return e
	}
	return invalidate(tx, id)
}

func invalidate(tx *sql.Tx, id string) error {
	ids, e := connections(tx)
	if e != nil {
		return e
	}
	for _, to := range ids {
		if _, e = tx.Exec("delete from fts"+to+" where id=?", id); e != nil {
			return e
		}
	}
	_, e = tx.Exec("delete from grants where id=?", id)
	return e
}

func (v *Vault) Delete(id string, rev int) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error { return v.deleteRecord(tx, id, rev) })
}

func (v *Vault) deleteRecord(tx *sql.Tx, id string, rev int) error {
	r, e := tx.Exec("delete from records where id=? and current=?", id, rev)
	if e != nil {
		return e
	}
	if n, _ := r.RowsAffected(); n != 1 {
		return domain.ErrConflict
	}
	if e = invalidate(tx, id); e != nil {
		return e
	}
	for _, stmt := range []string{"delete from proposals where record_id=?", "delete from shares where id=?", "delete from revisions where id=?"} {
		if _, e = tx.Exec(stmt, id); e != nil {
			return e
		}
	}
	return v.audit(tx, "owner", "delete", "done", fmt.Sprintf("%s@%d", id, rev))
}

func (v *Vault) Unshare(id, to string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		if _, e := lookup(tx, "id", to); e != nil {
			return e
		}
		if _, e := tx.Exec("delete from fts"+to+" where id=?", id); e != nil {
			return e
		}
		r, e := tx.Exec("delete from grants where recipient=? and id=?", to, id)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return domain.ErrConflict
		}
		return v.audit(tx, to, "unshare", "done", id)
	})
}
