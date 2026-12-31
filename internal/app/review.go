package app

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func (v *Vault) Approve(pid, to, text string, expires int64, pin bool) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	id := rand.Text()
	e := v.write(func(tx *sql.Tx) error {
		var p domain.Proposal
		var raw, space string
		if tx.QueryRow("select payload,space from proposals join connections on sender=connections.id where proposals.id=? and state='pending'", pid).Scan(&raw, &space) != nil || json.Unmarshal([]byte(raw), &p) != nil {
			return domain.ErrConflict
		}
		if _, e := tx.Exec("update proposals set state='approved' where id=?", pid); e != nil {
			return e
		}
		if e := v.insert(tx, id, space, p.Text); e != nil {
			return e
		}
		if to == "" && text == "" {
			return nil
		}
		return v.grant(tx, id, 1, to, text, expires, pin)
	})
	if e != nil {
		return "", e
	}
	return id, nil
}

func (v *Vault) insert(tx *sql.Tx, id, space, body string) error {
	if _, e := tx.Exec("insert into records values(?,?,1)", id, space); e != nil {
		return e
	}
	_, e := tx.Exec("insert into revisions values(?,1,?,?)", id, body, v.clock().UTC().Format(time.RFC3339))
	return e
}

func (v *Vault) Correct(id string, rev int, body string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		if (domain.Proposal{Text: body, Kind: "fact", IdempotencyKey: "owner"}).Validate() != nil {
			return domain.ErrInvalid
		}
		r, e := tx.Exec("update records set current=current+1 where id=? and current=?", id, rev)
		if e != nil {
			return e
		}
		if n, _ := r.RowsAffected(); n != 1 {
			return domain.ErrConflict
		}
		if _, e = tx.Exec("insert into revisions values(?,?,?,?)", id, rev+1, body, v.clock().UTC().Format(time.RFC3339)); e != nil {
			return e
		}
		for _, r := range "ABCDE" {
			recipient := string(r)
			var n int
			if e = tx.QueryRow("select count(*) from grants where recipient=? and id=?", recipient, id).Scan(&n); e != nil {
				return e
			}
			if n > 0 {
				if _, e = tx.Exec("delete from fts"+recipient+" where id=?", id); e != nil {
					return e
				}
			}
		}
		_, e = tx.Exec("delete from grants where id=?", id)
		return e
	})
}

func (v *Vault) Share(id string, rev int, to, text string, expires int64, pin bool) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error { return v.grant(tx, id, rev, to, text, expires, pin) })
}

func (v *Vault) grant(tx *sql.Tx, id string, rev int, to, text string, expires int64, pin bool) error {
	if (domain.Proposal{Text: text, Kind: "fact", IdempotencyKey: "owner"}).Validate() != nil {
		return domain.ErrInvalid
	}
	c, e := lookup(tx, "id", to)
	if e != nil {
		return e
	}
	var g domain.Grant
	g.Recipient = to
	g.Revision = rev
	g.Expires = expires
	if tx.QueryRow("select space,current from records where id=?", id).Scan(&g.Space, &g.Current) != nil || rev != g.Current {
		return domain.ErrConflict
	}
	if !g.Visible(c.Connection, to, v.clock().Unix()) {
		return domain.ErrDenied
	}
	if _, e = tx.Exec("insert or replace into grants values(?,?,?,?,?,?)", to, id, rev, expires, pin, text); e != nil {
		return e
	}
	if _, e = tx.Exec("delete from fts"+to+" where id=?", id); e != nil {
		return e
	}
	if _, e = tx.Exec("insert into fts"+to+" values(?,?)", id, text); e != nil {
		return e
	}
	return v.audit(tx, to, "grant", "allow", fmt.Sprintf("%s@%d", id, rev))
}

func (v *Vault) Revoke(to string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		c, e := lookup(tx, "id", to)
		if e != nil {
			return e
		}
		if _, e = tx.Exec("update connections set revoked=1 where id=?", to); e != nil {
			return e
		}
		if _, e = tx.Exec("delete from grants where recipient=?", to); e != nil {
			return e
		}
		if _, e = tx.Exec("delete from fts" + c.ID); e != nil {
			return e
		}
		return v.audit(tx, to, "revoke", "done", "")
	})
}
