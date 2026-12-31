package app

import (
	"database/sql"

	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/storage"
)

func createIndex(tx *sql.Tx, id string) error {
	if !domain.ValidName(id) {
		return domain.ErrInvalid
	}
	_, err := tx.Exec("create virtual table fts" + id + " using fts5(id UNINDEXED,body,labels)")
	if err != nil {
		return err
	}
	_, err = tx.Exec("insert into fts" + id + "(fts" + id + ",rank) values('secure-delete',1)")
	return err
}

func connections(tx *sql.Tx) ([]string, error) {
	rows, e := tx.Query("select id from connections")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if e = rows.Scan(&id); e != nil {
			return nil, e
		}
		if !domain.ValidName(id) {
			return nil, domain.ErrInvalid
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

func migrate(tx *sql.Tx) error {
	var version int
	if e := tx.QueryRow("pragma user_version").Scan(&version); e != nil {
		return e
	}
	switch version {
	case 4:
		return nil
	case 3:
		return migrateNotes(tx)
	case 1:
		if err := migrateAlpha(tx); err != nil {
			return err
		}
	case 2:
	default:
		return domain.ErrUnavailable
	}
	// A pre-consent auto flag is not evidence that the owner saw the new terms.
	_, err := tx.Exec(`alter table connections add column paused integer not null default 0 check(paused in (0,1));
 update connections set auto=0;
 pragma user_version=3;`)
	if err != nil {
		return err
	}
	return migrateNotes(tx)
}

func migrateNotes(tx *sql.Tx) error {
	_, err := tx.Exec(`create table note_sources(
 ref blob primary key not null,
 revision integer not null,
 record_id text unique references records(id) on delete set null
 );
 pragma user_version=4;`)
	return err
}

func migrateAlpha(tx *sql.Tx) error {
	if _, e := tx.Exec(storage.Alpha); e != nil {
		return e
	}
	ids, e := connections(tx)
	if e != nil {
		return e
	}
	for _, id := range ids {
		if _, e = tx.Exec("drop table fts" + id); e != nil {
			return e
		}
		if e = createIndex(tx, id); e != nil {
			return e
		}
		if _, e = tx.Exec("insert into fts"+id+" select id,body,labels from grants where recipient=?", id); e != nil {
			return e
		}
	}
	return nil
}
