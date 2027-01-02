package app

import (
	"database/sql"
	"strings"
	"unicode/utf8"

	"github.com/ronli-io/memosatchel/internal/domain"
)

type DesktopPage struct {
	Spaces      []string
	Connections []DesktopConnection
	Records     []DesktopRecord
	More        bool
}

type DesktopConnection struct {
	ID, Space, Scope string
}

type DesktopRecord struct {
	ID, Space, Kind, Body string
	Rev                   int
	Recipients            []string
	Unsupported           bool
}

// Desktop is a private owner snapshot. Never expose this through model tools.
// Search only current private wording, with SQLite's ASCII case folding.
func (v *Vault) Desktop(query string, offset int) (DesktopPage, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	page := DesktopPage{Spaces: []string{}, Connections: []DesktopConnection{}, Records: []DesktopRecord{}}
	err := v.write(func(tx *sql.Tx) error {
		if offset < 0 || !utf8.ValidString(query) || strings.ContainsRune(query, 0) || utf8.RuneCountInString(query) > 2000 {
			return domain.ErrInvalid
		}
		now := v.clock().Unix()
		if err := page.metadata(tx, now); err != nil {
			return err
		}
		return page.records(tx, now, query, offset)
	})
	if err != nil {
		return DesktopPage{}, err
	}
	return page, nil
}

func (p *DesktopPage) metadata(tx *sql.Tx, now int64) error {
	rows, err := tx.Query(`select name,'','' from spaces
        union all select space,id,case when reader and writer then 'both'
            when reader then 'read' else 'propose' end
        from connections where revoked=0 and (expires=0 or expires>?)
        order by 2,1`, now)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var c DesktopConnection
		if err := rows.Scan(&c.Space, &c.ID, &c.Scope); err != nil {
			return err
		}
		if c.ID == "" {
			p.Spaces = append(p.Spaces, c.Space)
		} else {
			p.Connections = append(p.Connections, c)
		}
	}
	return rows.Err()
}

// Page before joining grants so multiple recipients never split a record.
// A record's expiry ends sharing, but the owner can still inspect its contents.
func (p *DesktopPage) records(tx *sql.Tx, now int64, query string, offset int) error {
	const size = 20
	rows, err := tx.Query(`with page as (
        select r.rowid as seq,r.id,r.space,r.kind,r.current,r.expires,v.body
        from records r join revisions v on v.id=r.id and v.rev=r.current
        where instr(lower(v.body),lower(?))>0
        order by r.rowid desc limit ? offset ?
    )
    select p.id,p.space,p.kind,p.current,p.body,c.id,
        exists(select 1 from unsupported u where u.record_id=p.id and u.rev=p.current)
    from page p left join grants g on g.id=p.id and g.rev=p.current
        and (p.expires=0 or p.expires>?) and (g.expires=0 or g.expires>?)
    left join connections c on c.id=g.recipient and c.space=p.space
        and c.reader=1 and c.revoked=0 and (c.expires=0 or c.expires>?)
    order by p.seq desc,c.id`, query, size+1, offset, now, now, now)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var r DesktopRecord
		var recipient sql.NullString
		if err := rows.Scan(&r.ID, &r.Space, &r.Kind, &r.Rev, &r.Body, &recipient, &r.Unsupported); err != nil {
			return err
		}
		if n := len(p.Records); n == 0 || p.Records[n-1].ID != r.ID {
			if n == size {
				p.More = true
				break
			}
			r.Recipients = []string{}
			p.Records = append(p.Records, r)
		}
		if recipient.Valid {
			last := &p.Records[len(p.Records)-1]
			last.Recipients = append(last.Recipients, recipient.String)
		}
	}
	return rows.Err()
}
