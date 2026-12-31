package app

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func (v *Vault) CreateSpace(name string) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.write(func(tx *sql.Tx) error {
		if !domain.ValidName(name) {
			return domain.ErrInvalid
		}
		res, err := tx.Exec("insert into spaces(name) select ? where not exists(select 1 from spaces where name=? collate nocase)", name, name)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return domain.ErrConflict
		}
		return nil
	})
}

func (v *Vault) AddConnection(id, space, scope string, expires int64) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	var created string
	err := v.write(func(tx *sql.Tx) error {
		read, propose := scope == "read" || scope == "both", scope == "propose" || scope == "both"
		if !domain.ValidName(id) || !domain.ValidName(space) || (!read && !propose) || (expires != 0 && expires <= v.clock().Unix()) {
			return domain.ErrInvalid
		}
		// SQLite identifiers and some filesystems are case-insensitive.
		var exists, duplicate bool
		err := tx.QueryRow(`select exists(select 1 from spaces where name=?),
			exists(select 1 from connections where id=? collate nocase)`, space, id).Scan(&exists, &duplicate)
		if err != nil {
			return err
		}
		if !exists {
			return domain.ErrInvalid
		}
		if duplicate {
			return domain.ErrConflict
		}

		token := rand.Text() + rand.Text()
		if _, err = tx.Exec("insert into connections(id,token,space,reader,writer,expires) values(?,?,?,?,?,?)", id, token, space, read, propose, expires); err != nil {
			return err
		}
		if err = createIndex(tx, id); err != nil {
			return err
		}
		if err = v.audit(tx, id, "connect", "allow", ""); err != nil {
			return err
		}

		path := filepath.Join(v.dir, id+".token")
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if errors.Is(err, os.ErrExist) {
			return domain.ErrConflict
		}
		if err != nil {
			return err
		}
		created = path
		_, err = f.WriteString(token)
		if err == nil {
			err = f.Sync()
		}
		return errors.Join(err, f.Close())
	})
	if err != nil && created != "" {
		// Only remove a file exclusively created by this attempt.
		if cleanup := os.Remove(created); cleanup != nil {
			return errors.Join(err, cleanup)
		}
	}
	return err
}

func readCredential(dir, id string) (string, error) {
	if !domain.ValidName(id) {
		return "", domain.ErrInvalid
	}
	path := filepath.Join(dir, id+".token")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() == 0 || info.Size() > 256 {
		return "", domain.ErrDenied
	}
	value, err := os.ReadFile(path)
	if err != nil {
		return "", domain.ErrDenied
	}
	return string(value), nil
}

// credential binds the on-disk bearer to the explicitly selected identity.
// An edited or swapped token file must never change the preview recipient.
func (v *Vault) credential(id string) (identity, string, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	var c identity
	var token string
	err := v.write(func(tx *sql.Tx) error {
		var err error
		token, err = readCredential(v.dir, id)
		if err != nil {
			return err
		}
		c, err = lookup(tx, "token", token)
		if err != nil || c.ID != id {
			return domain.ErrDenied
		}
		return nil
	})
	if err != nil {
		return identity{}, "", err
	}
	return c, token, nil
}

// TestConnection checks the credential on disk against the intended scope.
func (v *Vault) TestConnection(id string) (string, error) {
	c, _, err := v.credential(id)
	if err != nil {
		return "", err
	}
	now := v.clock().Unix()
	read, propose := c.Allows("recall", now), c.Allows("propose", now)
	var scope string
	switch {
	case read && propose:
		scope = "both"
	case read:
		scope = "read"
	case propose:
		scope = "propose"
	default:
		return "", domain.ErrDenied
	}
	return fmt.Sprintf("%s %s %s expires=%d", c.ID, c.Space, scope, c.Expires), nil
}
