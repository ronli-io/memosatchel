package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func (v *Vault) Activity() (string, error) { return v.ActivityPage(0) }

func (v *Vault) ActivityPage(offset int) (string, error) {
	if offset < 0 {
		return "", domain.ErrInvalid
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	var b strings.Builder
	e := v.write(func(tx *sql.Tx) error {
		rows, e := tx.Query("select at,recipient,operation,decision,versions from events order by rowid desc limit 30 offset ?", offset)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var at int64
			var who, op, decision, ids string
			if e = rows.Scan(&at, &who, &op, &decision, &ids); e != nil {
				return e
			}
			fmt.Fprintln(&b, at, who, op, decision, ids)
		}
		return rows.Err()
	})
	return b.String(), e
}

type Pending struct {
	ID, Sender, Text, Space, Kind, Target, Previous string
	Rev                                             int
}

func (v *Vault) Inbox() ([]Pending, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var result []Pending
	e := v.write(func(tx *sql.Tx) error {
		rows, e := tx.Query("select p.id,p.sender,p.payload,c.space,coalesce(r.body,'') from proposals p join connections c on c.id=p.sender left join records m on m.id=p.record_id left join revisions r on r.id=m.id and r.rev=m.current where p.state='pending' order by p.rowid limit 20")
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var p Pending
			var raw string
			var input domain.Proposal
			if e = rows.Scan(&p.ID, &p.Sender, &raw, &p.Space, &p.Previous); e != nil {
				return e
			}
			if e = json.Unmarshal([]byte(raw), &input); e != nil {
				return e
			}
			p.Text = input.Text
			p.Target = input.TargetID
			p.Kind = input.Kind
			p.Rev = input.ExpectedRevision
			result = append(result, p)
		}
		return rows.Err()
	})
	return result, e
}
