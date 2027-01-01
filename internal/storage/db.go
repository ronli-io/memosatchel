// Package storage opens only keyed SQLCipher databases.
package storage

import (
	"context"
	"database/sql"
	"database/sql/driver"
	_ "embed"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"github.com/mattn/go-sqlite3"
)

// IsFull recognizes SQLite's capacity error without relying on driver text.
func IsFull(err error) bool {
	var failure sqlite3.Error
	return errors.As(err, &failure) && failure.Code == sqlite3.ErrFull
}

type connector struct {
	dsn string
	d   *sqlite3.SQLiteDriver
}

func (c connector) Driver() driver.Driver { return c.d }

func (c connector) Connect(context.Context) (driver.Conn, error) { return c.d.Open(c.dsn) }

func Open(path string, key []byte, create bool) (*sql.DB, error) {
	if len(key) != 32 || !filepath.IsAbs(path) {
		return nil, errors.New("invalid vault parameters")
	}
	if create {
		f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return nil, e
		}
		if e = f.Close(); e != nil {
			return nil, e
		}
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: "mode=rw&key=" + url.QueryEscape(fmt.Sprintf("x'%x'", key))}
	d := &sqlite3.SQLiteDriver{ConnectHook: func(c *sqlite3.SQLiteConn) error {
		// Raw SQLCipher key, generated uniformly by the owner. No user input in SQL.
		_, err := c.Exec(`PRAGMA cipher_log_level=NONE; PRAGMA temp_store=MEMORY; PRAGMA synchronous=FULL; PRAGMA foreign_keys=ON; PRAGMA secure_delete=ON`, nil)
		return err
	}}
	db := sql.OpenDB(connector{u.String(), d})
	db.SetMaxOpenConns(1)
	var version string
	if err := db.QueryRow("PRAGMA cipher_version").Scan(&version); err != nil || version == "" {
		db.Close()
		return nil, errors.New("SQLCipher required")
	}
	var n int
	if db.QueryRow("select count(*) from sqlite_master").Scan(&n) != nil || (!create && n == 0) {
		db.Close()
		return nil, errors.New("unlock failed")
	}
	if db.QueryRow("pragma cipher_status").Scan(&n) != nil || n != 1 {
		db.Close()
		return nil, errors.New("inactive cipher")
	}
	if create {
		if _, err := db.Exec("create virtual table temp.feature_check using fts5(body); drop table temp.feature_check"); err != nil {
			db.Close()
			return nil, err
		}
	}
	return db, nil
}

//go:embed schema.sql
var Schema string

//go:embed alpha.sql
var Alpha string
