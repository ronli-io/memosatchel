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
	if version == 2 {
		return nil
	}
	if version != 1 {
		return domain.ErrUnavailable
	}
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
