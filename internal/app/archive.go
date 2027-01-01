package app

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// ArchivePlan is an owner-only, single-use confirmation bound to one unlock.
// No transcript bytes or path are retained between commands.
type ArchivePlan struct {
	session           *sql.DB
	used              *atomic.Bool
	action, id, space string
	expires           int64
	size              int
	digest            [32]byte
	links             []archiveLink
}

type archiveLink struct {
	id                      string
	linked, current, others int
	effect                  domain.ArchiveDisposition
}

func (p *ArchivePlan) Summary() string {
	var out strings.Builder
	switch p.action {
	case "save":
		fmt.Fprintf(&out, "Save %d bytes of private transcript in %s until %d? The original file stays on disk. No model access or portable backup.", p.size, p.space, p.expires)
	case "read":
		fmt.Fprintf(&out, "Display archive %s once in this terminal? Scrollback may retain the transcript.", p.id)
	default:
		fmt.Fprintf(&out, "Permanently remove archive %s? Linked records: %d. Flagged facts lose prior grants. Deleted facts lose all history.", p.id, len(p.links))
		for _, link := range p.links {
			fmt.Fprintf(&out, "\n%s linked=%d current=%d other_sources=%d effect=%s", link.id, link.linked, link.current, link.others, link.effect)
		}
	}
	return out.String()
}

func (v *Vault) PreviewArchive(space string, expires int64, data []byte) (*ArchivePlan, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.db == nil {
		return nil, domain.ErrLocked
	}
	if !domain.ValidName(space) || domain.ValidateTranscript(data, v.clock().Unix(), expires) != nil {
		return nil, domain.ErrInvalid
	}
	var found bool
	if e := v.db.QueryRow("select exists(select 1 from spaces where name=?)", space).Scan(&found); e != nil || !found {
		return nil, domain.ErrDenied
	}
	return &ArchivePlan{session: v.db, used: new(atomic.Bool), action: "save", space: space, expires: expires, size: len(data), digest: sha256.Sum256(data)}, nil
}

func (v *Vault) PlanArchive(id, action string) (*ArchivePlan, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if action != "read" && action != "keep" && action != "delete" {
		return nil, domain.ErrInvalid
	}
	p := &ArchivePlan{session: v.db, used: new(atomic.Bool), id: id, action: action}
	err := v.write(func(tx *sql.Tx) error {
		if e := tx.QueryRow("select expires from archives where id=? and expires>?", id, v.clock().Unix()).Scan(&p.expires); e != nil {
			return domain.ErrDenied
		}
		if action != "read" {
			links, e := archiveLinks(tx, id, action == "delete")
			if e != nil {
				return e
			}
			p.links = links
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (v *Vault) ConfirmArchive(p *ArchivePlan, data []byte) (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if p == nil || p.session == nil || p.session != v.db || p.used == nil || p.used.Swap(true) {
		return "", domain.ErrDenied
	}
	var result string
	err := v.write(func(tx *sql.Tx) error {
		now := v.clock().Unix()
		if now >= p.expires {
			return domain.ErrDenied
		}
		switch p.action {
		case "save":
			if domain.ValidateTranscript(data, now, p.expires) != nil || sha256.Sum256(data) != p.digest {
				return domain.ErrConflict
			}
			result = rand.Text()
			if _, e := tx.Exec("insert into archives(id,space,expires,body) values(?,?,?,?)", result, p.space, p.expires, data); e != nil {
				return e
			}
		case "read":
			if e := tx.QueryRow("select body from archives where id=? and expires>?", p.id, now).Scan(&result); e != nil {
				return domain.ErrDenied
			}
		case "keep", "delete":
			links, e := archiveLinks(tx, p.id, p.action == "delete")
			if e != nil {
				return e
			}
			if !slices.Equal(links, p.links) {
				return domain.ErrConflict
			}
			if e = v.removeArchive(tx, p.id, links); e != nil {
				return e
			}
		default:
			return domain.ErrDenied
		}
		return v.audit(tx, "owner", "archive", p.action, "")
	})
	if err != nil {
		return "", err
	}
	return result, nil
}

func (v *Vault) Archives() (string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var out strings.Builder
	err := v.write(func(tx *sql.Tx) error {
		rows, e := tx.Query("select id,space,expires,length(body) from archives where expires>? order by expires,id", v.clock().Unix())
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var id, space string
			var expires, size int64
			if e := rows.Scan(&id, &space, &expires, &size); e != nil {
				return e
			}
			fmt.Fprintf(&out, "%s in %s expires=%d bytes=%d\n", id, space, expires, size)
		}
		return rows.Err()
	})
	if err != nil {
		return "", err
	}
	if out.Len() == 0 {
		return "No archives", nil
	}
	return out.String(), nil
}

func (v *Vault) LinkArchive(archive, id string, rev int) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		now := v.clock().Unix()
		// Reassigning a link must not erase the old revision's evidence history.
		if _, e := tx.Exec(`insert or ignore into unsupported(record_id,rev)
 select record_id,rev from archive_links where archive=? and record_id=? and rev<>?`, archive, id, rev); e != nil {
			return e
		}
		r, e := tx.Exec(`insert into archive_links(archive,record_id,rev)
 select a.id,r.id,r.current from archives a join records r on a.space=r.space
 where a.id=? and r.id=? and r.current=? and a.expires>? and (r.expires=0 or r.expires>?)
 on conflict(archive,record_id) do update set rev=excluded.rev`, archive, id, rev, now, now)
		if e != nil {
			return e
		}
		if n, e := r.RowsAffected(); e != nil || n != 1 {
			return domain.ErrDenied
		}
		if _, e = tx.Exec("delete from unsupported where record_id=? and rev=?", id, rev); e != nil {
			return e
		}
		return v.audit(tx, "owner", "archive", "linked", "")
	})
}
