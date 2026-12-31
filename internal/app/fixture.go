package app

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"strconv"
)

// StartFixture seeds a fresh benchmark-only vault. Never reopen user data.
func StartFixture(dir string) (func(), error) {
	v := New(dir)
	v.fixture = true
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	if e := v.Unlock(key, true); e != nil {
		return nil, e
	}
	e := v.write(func(tx *sql.Tx) error {
		for n := 0; n < 10000; n++ {
			to := string(rune('B' + n%4))
			id := strconv.Itoa(n)
			text := "warehouse item" + id
			if n < 4 {
				text = "expiredonly"
			} else if n < 8 {
				text = "revokedonly"
			}
			if e := v.insert(tx, id, "Inventory", "private"); e != nil {
				return e
			}
			if _, e := tx.Exec("insert into grants values(?,?,1,0,0,?,'')", to, id, text); e != nil {
				return e
			}
			if _, e := tx.Exec("insert into fts"+to+" values(?,?,'')", id, text); e != nil {
				return e
			}
			if n < 4 {
				if _, e := tx.Exec("update grants set expires=1 where id=?", id); e != nil {
					return e
				}
			} else if n < 8 {
				if _, e := tx.Exec("delete from grants where id=?", id); e != nil {
					return e
				}
				// Leave a deliberately stale candidate to exercise the serving join.
			}
		}
		return nil
	})
	if e != nil {
		v.Lock()
		return nil, fmt.Errorf("seed: %w", e)
	}
	stop, e := v.Listen()
	if e != nil {
		v.Lock()
	}
	return stop, e
}
