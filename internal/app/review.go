package app

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func (v *Vault) Share(id string, rev int, to, text string, expires int64, pin bool) error {
	return v.ShareLabels(id, rev, to, text, expires, pin, "")
}

func (v *Vault) ShareLabels(id string, rev int, to, text string, expires int64, pin bool, labels string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error { return v.grant(tx, id, rev, to, text, expires, pin, labels) })
}

func (v *Vault) grant(tx *sql.Tx, id string, rev int, to, text string, expires int64, pin bool, labels string) error {
	if !validBody("fact", text) || len(labels) > 512 || domain.Sensitive(labels) || !utf8.ValidString(labels) || strings.IndexFunc(labels, unicode.IsControl) >= 0 || strings.IndexFunc(text, unicode.IsControl) >= 0 {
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
	var deadline int64
	if tx.QueryRow("select space,current,expires from records where id=?", id).Scan(&g.Space, &g.Current, &deadline) != nil || rev != g.Current {
		return domain.ErrConflict
	}
	if (deadline != 0 && deadline <= v.clock().Unix()) || !g.Visible(c.Connection, to, v.clock().Unix()) {
		return domain.ErrDenied
	}
	result, e := tx.Exec("insert or replace into grants(recipient,id,rev,expires,pinned,body,labels) values(?,?,?,?,?,?,?)", to, id, rev, expires, pin, text, labels)
	if e != nil {
		return e
	}
	posting, e := result.LastInsertId()
	if e != nil {
		return e
	}
	if _, e = tx.Exec("delete from fts"+to+" where id=?", id); e != nil {
		return e
	}
	if _, e = tx.Exec("insert into fts"+to+"(rowid,id,body,labels) values(?,?,?,?)", posting, id, text, labels); e != nil {
		return e
	}
	if _, e = tx.Exec("insert into shares values(?,?,?,?,?,?)", id, rev, to, text, labels, v.clock().Unix()); e != nil {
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

// Decision is owner input. Private and outbound text never default to each other.
type Decision struct {
	ProposalID, Edit, To, Text string
	Expires                    int64
	Pin                        bool
}

func (v *Vault) Approve(pid, to, text string, expires int64, pin bool) (string, error) {
	ids, e := v.ApproveBatch([]Decision{{ProposalID: pid, To: to, Text: text, Expires: expires, Pin: pin}})
	if e != nil {
		return "", e
	}
	return ids[0], nil
}

func (v *Vault) ApproveBatch(ds []Decision) ([]string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var ids []string
	e := v.write(func(tx *sql.Tx) error {
		if len(ds) == 0 || len(ds) > 20 {
			return domain.ErrInvalid
		}
		for _, d := range ds {
			id, e := v.approve(tx, d)
			if e != nil {
				return e
			}
			ids = append(ids, id)
		}
		return nil
	})
	if e != nil {
		return nil, e
	}
	return ids, nil
}

func (v *Vault) editAllowed(tx *sql.Tx, c identity, p domain.Proposal) error {
	now := v.clock().Unix()
	var rev int
	if !c.Allows("recall", now) || tx.QueryRow(`select current from records r join grants g on r.id=g.id and r.current=g.rev
 where g.recipient=? and r.id=? and r.space=? and (r.expires=0 or r.expires>?) and (g.expires=0 or g.expires>?)`, c.ID, p.TargetID, c.Space, now, now).Scan(&rev) != nil {
		return domain.ErrDenied
	}
	if rev != p.ExpectedRevision {
		return domain.ErrConflict
	}
	return nil
}

func (v *Vault) approve(tx *sql.Tx, d Decision) (string, error) {
	var sender, raw string
	if tx.QueryRow("select sender,payload from proposals where id=? and state='pending'", d.ProposalID).Scan(&sender, &raw) != nil {
		return "", domain.ErrConflict
	}
	c, e := lookup(tx, "id", sender)
	if e != nil || !c.Allows("propose", v.clock().Unix()) {
		return "", domain.ErrDenied
	}
	var p domain.Proposal
	if json.Unmarshal([]byte(raw), &p) != nil || p.Validate() != nil {
		return "", domain.ErrInvalid
	}
	body, source := p.Text, sender
	if d.Edit != "" {
		body = d.Edit
		source = "owner"
	}
	id := p.TargetID
	rev := 1
	if id == "" {
		id = rand.Text()
		e = v.add(tx, id, c.Space, p.Kind, "", body, source, 0)
	} else {
		if e = v.editAllowed(tx, c, p); e != nil {
			return "", e
		}
		rev = p.ExpectedRevision + 1
		e = v.correct(tx, id, p.ExpectedRevision, body, source)
	}
	if e != nil {
		return "", e
	}
	if _, e = tx.Exec("update proposals set state='approved',record_id=? where id=?", id, d.ProposalID); e != nil {
		return "", e
	}
	if d.To != "" || d.Text != "" {
		if e = v.grant(tx, id, rev, d.To, d.Text, d.Expires, d.Pin, ""); e != nil {
			return "", e
		}
	}
	return id, v.audit(tx, sender, "review", "approved", fmt.Sprintf("%s@%d", id, rev))
}

func (v *Vault) Reject(pid string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error { return v.reject(tx, pid) })
}

func (v *Vault) reject(tx *sql.Tx, pid string) error {
	r, e := tx.Exec("update proposals set state='rejected' where id=? and state='pending'", pid)
	if e != nil {
		return e
	}
	if n, _ := r.RowsAffected(); n != 1 {
		return domain.ErrConflict
	}
	return v.audit(tx, "owner", "review", "rejected", pid)
}

func (v *Vault) Auto(id string, enable bool) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		c, e := lookup(tx, "id", id)
		if e != nil || !c.Allows("propose", v.clock().Unix()) {
			return domain.ErrDenied
		}
		if _, e = tx.Exec("update connections set auto=? where id=?", enable, id); e != nil {
			return e
		}
		return v.audit(tx, id, "auto", fmt.Sprint(enable), "")
	})
}

// SetPaused serializes the owner decision with proposals and their approval.
// Resuming requires fresh consent before any automatic capture.
func (v *Vault) SetPaused(id string, paused bool) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		c, err := lookup(tx, "id", id)
		if err != nil || !c.CanConfigureCapture(v.clock().Unix()) {
			return domain.ErrDenied
		}
		if c.Paused == paused {
			return domain.ErrConflict
		}
		if _, err = tx.Exec("update connections set paused=?,auto=0 where id=?", paused, id); err != nil {
			return err
		}
		decision := "resumed"
		if paused {
			decision = "paused"
		}
		return v.audit(tx, id, "capture", decision, "")
	})
}
