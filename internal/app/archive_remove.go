package app

import (
	"database/sql"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func archiveLinks(tx *sql.Tx, id string, deleteFacts bool) ([]archiveLink, error) {
	rows, e := tx.Query(`select l.record_id,l.rev,r.current,
 (select count(*) from archive_links x where x.record_id=l.record_id and x.rev=l.rev and x.archive<>l.archive)
 from archive_links l join records r on l.record_id=r.id where l.archive=? order by l.record_id`, id)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var links []archiveLink
	for rows.Next() {
		var link archiveLink
		if e = rows.Scan(&link.id, &link.linked, &link.current, &link.others); e != nil {
			return nil, e
		}
		link.effect = domain.ArchiveEffect(link.linked, link.current, link.others, deleteFacts)
		links = append(links, link)
	}
	return links, rows.Err()
}

func (v *Vault) removeArchive(tx *sql.Tx, id string, links []archiveLink) error {
	r, e := tx.Exec("delete from archives where id=?", id)
	if e != nil {
		return e
	}
	if n, e := r.RowsAffected(); e != nil || n != 1 {
		return domain.ErrConflict
	}
	for _, link := range links {
		// Keep historical loss visible if the owner later restores this text.
		if link.linked != link.current && link.others == 0 {
			if _, e = tx.Exec("insert or ignore into unsupported(record_id,rev) values(?,?)", link.id, link.linked); e != nil {
				return e
			}
		}
		switch link.effect {
		case domain.ArchiveDelete:
			if e = v.deleteRecord(tx, link.id, link.current); e != nil {
				return e
			}
		case domain.ArchiveFlag:
			if _, e = tx.Exec("insert or replace into unsupported(record_id,rev) values(?,?)", link.id, link.current); e != nil {
				return e
			}
			if e = invalidate(tx, link.id); e != nil {
				return e
			}
		}
	}
	return nil
}

// Prune expired evidence in order so the last removed source flags the fact.
func (v *Vault) expireArchives(tx *sql.Tx) error {
	now := v.clock().Unix()
	for {
		var id string
		e := tx.QueryRow("select id from archives where expires<=? order by expires limit 1", now).Scan(&id)
		if e == sql.ErrNoRows {
			return nil
		}
		if e != nil {
			return e
		}
		links, e := archiveLinks(tx, id, false)
		if e != nil {
			return e
		}
		if e = v.removeArchive(tx, id, links); e != nil {
			return e
		}
		if e = v.audit(tx, "owner", "archive", "expired", ""); e != nil {
			return e
		}
	}
}
