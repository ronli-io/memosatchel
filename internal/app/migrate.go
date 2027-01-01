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
	case 8:
		return nil
	case 7:
		return migratePostings(tx)
	case 6:
		return migrateDecisions(tx)
	case 5:
		return migrateArchives(tx)
	case 4:
		return migrateCheckpoints(tx)
	case 3:
		return migrateNotes(tx)
	case 1:
		if _, err := tx.Exec(storage.Alpha); err != nil {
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
	if err != nil {
		return err
	}
	return migrateCheckpoints(tx)
}

func migrateCheckpoints(tx *sql.Tx) error {
	_, err := tx.Exec(`alter table note_sources add column local_rev integer not null default 1;
 alter table note_sources add column stream blob;
 create index note_stream on note_sources(stream) where record_id is not null;
 create table note_checkpoints(
 stream blob primary key not null, generation integer not null, committed integer not null,
 added integer not null, updated integer not null, skipped integer not null, missing integer not null
 );
 pragma user_version=5;`)
	if err != nil {
		return err
	}
	return migrateArchives(tx)
}

func migrateArchives(tx *sql.Tx) error {
	_, err := tx.Exec(`create table archives(
 id text primary key not null, space text not null references spaces(name),
 expires integer not null, body blob not null);
 create index archive_expiry on archives(expires);
 create table archive_links(
 archive text not null references archives(id) on delete cascade,
 record_id text not null references records(id) on delete cascade,
 rev integer not null, primary key(archive,record_id));
 create index archive_evidence on archive_links(record_id,rev);
 create table unsupported(record_id text primary key references records(id) on delete cascade, rev integer not null);
 pragma user_version=6;`)
	if err != nil {
		return err
	}
	return migrateDecisions(tx)
}

func migrateDecisions(tx *sql.Tx) error {
	_, err := tx.Exec(`alter table unsupported rename to old_unsupported;
 create table unsupported(record_id text not null references records(id) on delete cascade,
 rev integer not null, primary key(record_id,rev));
 insert into unsupported select record_id,rev from old_unsupported;
 drop table old_unsupported;
 create table note_decisions(
 record_id text not null references records(id) on delete cascade,
 fingerprint blob not null, primary key(record_id,fingerprint));
 pragma user_version=7;`)
	if err != nil {
		return err
	}
	return migratePostings(tx)
}

// Assign a permanent integer key to each grant version. FTS row IDs can
// then seek directly to grants, including after a database reorganization.
func migratePostings(tx *sql.Tx) error {
	if _, err := tx.Exec(`alter table grants rename to old_grants;
 create table grants(
 posting integer primary key autoincrement,
 recipient text not null,id text not null,rev integer not null,
 expires integer not null,pinned integer not null,body text not null,
 labels text not null default '', unique(recipient,id),
 foreign key(id,rev) references revisions);
 insert into grants(recipient,id,rev,expires,pinned,body,labels)
 select recipient,id,rev,expires,pinned,body,labels from old_grants;
 drop table old_grants;`); err != nil {
		return err
	}
	ids, e := connections(tx)
	if e != nil {
		return e
	}
	for _, id := range ids {
		if _, e = tx.Exec("drop table if exists fts" + id); e != nil {
			return e
		}
		if e = createIndex(tx, id); e != nil {
			return e
		}
		if _, e = tx.Exec("insert into fts"+id+"(rowid,id,body,labels) select posting,id,body,labels from grants where recipient=?", id); e != nil {
			return e
		}
	}
	_, e = tx.Exec("pragma user_version=8")
	return e
}
