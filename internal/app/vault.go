// Package app serializes vault access with owner changes, including lock.
package app

import (
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
	"github.com/ronli-io/memosatchel/internal/storage"
)

var ErrUnlockFull = errors.New("vault storage full during unlock")

type Vault struct {
	mu      sync.Mutex
	dir     string
	db      *sql.DB
	clock   func() time.Time
	rates   map[string]window
	fixture bool
}

type window struct {
	minute int64
	calls  int
}

func New(dir string) *Vault { return &Vault{dir: dir, clock: time.Now, rates: make(map[string]window)} }

func (v *Vault) Lock() {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.db != nil {
		v.db.Close()
		v.db = nil
	}
	clear(v.rates)
}

func (v *Vault) Unlock(key []byte, create bool) error {
	return v.open(key, create, false)
}

func (v *Vault) CreateEmpty(key []byte) error { return v.open(key, true, true) }

func (v *Vault) open(key []byte, create, empty bool) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.db != nil {
		return domain.ErrConflict
	}
	info, e := os.Lstat(v.dir)
	if e != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return domain.ErrDenied
	}
	db, e := storage.Open(filepath.Join(v.dir, "vault.db"), key, create)
	if e != nil {
		return e
	}
	return v.finishOpen(db, create, empty)
}

// finishOpen owns the keyed handle. The caller holds v.mu throughout
// migration so no reader can observe an unfinished or failed upgrade.
func (v *Vault) finishOpen(db *sql.DB, create, empty bool) error {
	v.db = db
	e := v.transaction(func(tx *sql.Tx) error {
		if create {
			if _, err := tx.Exec(storage.Schema); err != nil {
				return err
			}
		}
		if err := migrate(tx); err != nil {
			return err
		}
		if e := v.prune(tx); e != nil {
			return e
		}
		if create && !empty {
			return v.initialize(tx)
		}
		return nil
	})
	if e != nil {
		db.Close()
		v.db = nil
		if !create && storage.IsFull(e) {
			return ErrUnlockFull
		}
	}
	return e
}

func (v *Vault) prune(tx *sql.Tx) error {
	if err := v.expireArchives(tx); err != nil {
		return err
	}
	_, e := tx.Exec("delete from events where at<=?", v.clock().Unix()-30*86400)
	return e
}

func (v *Vault) write(fn func(*sql.Tx) error) error {
	return v.transaction(func(tx *sql.Tx) error {
		if e := v.prune(tx); e != nil {
			return e
		}
		return fn(tx)
	})
}

func (v *Vault) transaction(fn func(*sql.Tx) error) error {
	if v.db == nil {
		return domain.ErrLocked
	}
	tx, e := v.db.Begin()
	if e != nil {
		return e
	}
	defer tx.Rollback()
	if e = fn(tx); e != nil {
		return e
	}
	return tx.Commit()
}

func (v *Vault) initialize(tx *sql.Tx) error {

	ids := "ABC"
	if v.fixture {
		ids = "ABCDE"
	}
	for _, r := range ids {
		id := string(r)
		token := rand.Text() + rand.Text()
		space := "Inventory"
		if !v.fixture && id == "C" {
			space = "Other"
		}
		if _, e := tx.Exec("insert into connections(id,token,space,reader,writer) values(?,?,?,?,?)", id, token, space, id != "A", id == "A"); e != nil {
			return e
		}
		if e := createIndex(tx, id); e != nil {
			return e
		}
		f, e := os.OpenFile(filepath.Join(v.dir, id+".token"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			return e
		}
		_, e = f.WriteString(token)
		ce := f.Close()
		if e != nil {
			return e
		}
		if ce != nil {
			return ce
		}
	}
	return nil
}

type identity struct {
	domain.Connection
	ID string
}

func lookup(tx *sql.Tx, field, value string) (identity, error) {
	var c identity
	e := tx.QueryRow("select id,space,reader,writer,revoked,expires,paused from connections where "+field+"=?", value).Scan(&c.ID, &c.Space, &c.Read, &c.Propose, &c.Revoked, &c.Expires, &c.Paused)
	if e != nil || !domain.ValidName(c.ID) {
		return identity{}, domain.ErrDenied
	}
	return c, nil
}

func (v *Vault) authorize(tx *sql.Tx, token, op string) (identity, error) {
	c, e := lookup(tx, "token", token)
	if e != nil {
		return c, e
	}
	now := v.clock().Unix()
	w := v.rates[c.ID]
	if w.minute != now/60 {
		w = window{minute: now / 60}
	}
	w.calls++
	v.rates[c.ID] = w
	if w.calls > 600 && !v.fixture {
		return c, domain.ErrRateLimit
	}
	if !c.Allows(op, now) {
		return c, domain.ErrDenied
	}
	return c, nil
}

func (v *Vault) audit(tx *sql.Tx, id, op, decision, versions string) error {
	_, e := tx.Exec("insert into events values(?,?,?,?,?)", v.clock().Unix(), id, op, decision, versions)
	return e
}

func (v *Vault) Propose(token string, p domain.Proposal) (domain.Receipt, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.propose(token, p, localCapture)
}

type capturePolicy uint8

const (
	manualReview capturePolicy = iota
	localCapture
)

func (v *Vault) propose(token string, p domain.Proposal, policy capturePolicy) (domain.Receipt, error) {
	var out domain.Receipt
	e := v.write(func(tx *sql.Tx) error {
		c, e := v.authorize(tx, token, "propose")
		if e != nil {
			return e
		}
		if e = p.Validate(); e != nil {
			return e
		}
		payload, _ := json.Marshal(p)
		var old string
		e = tx.QueryRow("select id,payload,'pending' from proposals where sender=? and nonce=?", c.ID, p.IdempotencyKey).Scan(&out.ProposalID, &old, &out.Status)
		if e == nil {
			if old != string(payload) {
				return domain.ErrConflict
			}
			return nil
		}
		if e != sql.ErrNoRows {
			return e
		}

		if p.TargetID != "" {
			if e = v.editAllowed(tx, c, p); e != nil {
				return e
			}
		}
		var n int
		if e = tx.QueryRow("select count(*) from proposals where sender=? and state='pending'", c.ID).Scan(&n); e != nil {
			return e
		}
		if n >= 2048 {
			return domain.ErrRateLimit
		}
		out = domain.Receipt{ProposalID: rand.Text(), Status: "pending"}
		if _, e = tx.Exec("insert into proposals(id,sender,nonce,payload) values(?,?,?,?)", out.ProposalID, c.ID, p.IdempotencyKey, string(payload)); e != nil {
			return e
		}
		if p.TargetID != "" {
			if _, e = tx.Exec("update proposals set record_id=? where id=?", p.TargetID, out.ProposalID); e != nil {
				return e
			}
		}
		if policy == localCapture && p.LowRiskPreference() {
			var auto bool
			if e = tx.QueryRow("select auto from connections where id=?", c.ID).Scan(&auto); e != nil {
				return e
			}
			if auto {
				_, e = v.approve(tx, Decision{ProposalID: out.ProposalID})
				return e
			}
		}
		return v.audit(tx, c.ID, "propose", "pending", out.ProposalID)
	})
	if e != nil {
		return domain.Receipt{}, e
	}
	return out, nil
}

// Unlocked lets the owner console reject file access before reading input.
// The transaction still checks the lock independently.
func (v *Vault) Unlocked() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.db != nil
}
