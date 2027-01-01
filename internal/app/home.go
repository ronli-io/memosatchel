package app

import (
	"database/sql"
	"fmt"
	"io"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Home returns scope metadata only. The owner opens a record separately to see its text.
func (v *Vault) Home() (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.db == nil {
		return "Locked", nil
	}
	var b strings.Builder
	err := v.write(func(tx *sql.Tx) error {
		var pending int
		if e := tx.QueryRow("select count(*) from proposals where state='pending'").Scan(&pending); e != nil {
			return e
		}
		fmt.Fprintf(&b, "Unlocked · %d pending (inbox)\n", pending)
		rows, err := tx.Query(`select 'Space',name from spaces
    union all select 'Connection',id||' in '||space||' '||
      case when reader and writer then 'both' when reader then 'read' else 'propose' end||
      ' expires='||expires||' capture='||
      case when writer=0 then 'unavailable' when paused then 'paused'
      when auto then 'automatic' else 'manual' end from connections
      where revoked=0 and (expires=0 or expires>?)
    union all select 'Record',id||' rev='||current||' in '||space||' '||kind||' expires='||expires||
    case when exists(select 1 from unsupported u where u.record_id=records.id and u.rev=records.current) then ' unsupported' else '' end from records
    order by 1 desc,2`, v.clock().Unix())
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var group, metadata string
			if err = rows.Scan(&group, &metadata); err != nil {
				return err
			}
			fmt.Fprintf(&b, "%s %q\n", group, metadata)
		}
		return rows.Err()
	})
	if err != nil {
		return "", err
	}
	return b.String() + "Use inspect RECORD, test CONNECTION or activity.", nil
}

// Inspect is for the local owner terminal only. Quote untrusted strings for safe display.
func (v *Vault) Inspect(id string) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var b strings.Builder
	err := v.write(func(tx *sql.Tx) error {
		var space, kind, key string
		var current int
		var expires int64
		if err := tx.QueryRow("select space,kind,coalesce(fact_key,''),current,expires from records where id=?", id).Scan(&space, &kind, &key, &current, &expires); err != nil {
			return domain.ErrDenied
		}
		fmt.Fprintf(&b, "Record %q in %q · %q key=%q current=%d expires=%d\n", id, space, kind, key, current, expires)
		var unsupported bool
		if e := tx.QueryRow("select exists(select 1 from unsupported where record_id=? and rev=?)", id, current).Scan(&unsupported); e != nil {
			return e
		}
		if unsupported {
			b.WriteString("Evidence unsupported. Review before sharing.\n")
		}
		rows, err := tx.Query(`select rev,'Private',source,updated,body,'' from revisions where id=?
  union all select rev,'Shared',recipient,cast(at as text),body,labels from shares where id=?
  order by 1 desc,2,4`, id, id)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var rev int
			var action, actor, at, body, labels string
			if err = rows.Scan(&rev, &action, &actor, &at, &body, &labels); err != nil {
				return err
			}
			fmt.Fprintf(&b, "Revision %d %s %q at %q · %q labels=%q\n", rev, action, actor, at, body, labels)
		}
		return rows.Err()
	})
	if err != nil {
		return "", err
	}
	return b.String(), nil
}

// BriefFor binds the requested recipient to its actual file credential. Brief
// rechecks read permission and the preview at the moment of copying.
func (v *Vault) BriefFor(id, query string, preview []byte, dest io.Writer) ([]byte, error) {
	_, token, err := v.credential(id)
	if err != nil {
		return nil, err
	}
	return v.Brief(token, query, preview, dest)
}
