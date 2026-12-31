package app

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func (v *Vault) Activity() (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var b strings.Builder
	e := v.write(func(tx *sql.Tx) error {
		rows, e := tx.Query("select at,recipient,operation,decision,versions from events order by rowid desc limit 30")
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

type Pending struct{ ID, Sender, Text string }

func (v *Vault) Inbox() ([]Pending, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var result []Pending
	e := v.write(func(tx *sql.Tx) error {
		rows, e := tx.Query("select id,sender,payload from proposals where state='pending' order by rowid limit 20")
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var p Pending
			var raw string
			var input domain.Proposal
			if e = rows.Scan(&p.ID, &p.Sender, &raw); e != nil {
				return e
			}
			if e = json.Unmarshal([]byte(raw), &input); e != nil {
				return e
			}
			p.Text = input.Text
			result = append(result, p)
		}
		return rows.Err()
	})
	return result, e
}
