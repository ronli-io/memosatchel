package app

import (
	"bytes"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"filippo.io/age"
	"github.com/ronli-io/memosatchel/internal/domain"
)

var ErrHistory = errors.New("private history cannot be restored")

const MaxSnapshot = 64 << 20

// Portable records are deliberately distinct from the runtime schema.
// There is no field for connections, credentials, rules or disclosure rights.
type snapshot struct {
	Version int      `json:"schema_version"`
	Spaces  []string `json:"spaces"`
	Records []record `json:"records"`
}

type record struct {
	ID      string     `json:"-"`
	Space   string     `json:"space"`
	Kind    string     `json:"kind"`
	Key     string     `json:"key"`
	Expires int64      `json:"expires"`
	History []revision `json:"revisions"`
}

type revision struct {
	Text    string `json:"text"`
	Source  string `json:"source"`
	Updated string `json:"updated_at"`
}

// Enforce the same snapshot policy in both directions, including old revisions.
func (s snapshot) valid() bool {
	if s.Version != 1 || len(s.Spaces) == 0 || s.Records == nil {
		return false
	}
	spaces := map[string]string{}
	for _, name := range s.Spaces {
		key := strings.ToLower(name)
		if !domain.ValidName(name) || spaces[key] != "" {
			return false
		}
		spaces[key] = name
	}
	for _, m := range s.Records {
		if m.Space == "" || spaces[strings.ToLower(m.Space)] != m.Space || !domain.ValidKey(m.Key) || m.Expires < 0 || len(m.History) == 0 {
			return false
		}
		for _, r := range m.History {
			if !validBody(m.Kind, r.Text) || (r.Source != "owner" && r.Source != "legacy" && r.Source != "historical" && !domain.ValidName(r.Source)) {
				return false
			}
			if _, e := time.Parse(time.RFC3339, r.Updated); e != nil {
				return false
			}
		}
	}
	return true
}

func (v *Vault) Export() ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	s := snapshot{Version: 1, Records: []record{}}
	e := v.write(func(tx *sql.Tx) error {
		spaces, e := tx.Query("select name from spaces order by name")
		if e != nil {
			return e
		}
		defer spaces.Close()
		for spaces.Next() {
			var name string
			if e = spaces.Scan(&name); e != nil {
				return e
			}
			s.Spaces = append(s.Spaces, name)
		}
		if e = spaces.Err(); e != nil {
			return e
		}
		rows, e := tx.Query(`select m.id,m.space,m.kind,m.fact_key,m.expires,r.rev,r.body,r.source,r.updated
 from records m join revisions r on r.id=m.id order by m.rowid,r.rev`)
		if e != nil {
			return e
		}
		defer rows.Close()
		for rows.Next() {
			var m record
			var r revision
			var rev int
			if e = rows.Scan(&m.ID, &m.Space, &m.Kind, &m.Key, &m.Expires, &rev, &r.Text, &r.Source, &r.Updated); e != nil {
				return e
			}
			if rev == 1 {
				s.Records = append(s.Records, m)
			}
			if len(s.Records) == 0 {
				return domain.ErrConflict
			}
			last := &s.Records[len(s.Records)-1]
			if last.ID != m.ID || len(last.History)+1 != rev {
				return domain.ErrConflict
			}
			last.History = append(last.History, r)
		}
		return rows.Err()
	})
	if e != nil {
		return nil, e
	}
	if !s.valid() {
		return nil, ErrHistory
	}
	data, e := json.Marshal(s)
	if len(data) > MaxSnapshot {
		return nil, domain.ErrInvalid
	}
	return data, e
}

func (v *Vault) Backup(ciphertext, identity io.Writer) error {
	data, e := v.Export()
	if e != nil {
		return e
	}
	defer clear(data)
	key, e := age.GenerateX25519Identity()
	if e != nil {
		return e
	}
	if _, e = io.WriteString(identity, key.String()+"\n"); e != nil {
		return e
	}
	out, e := age.Encrypt(ciphertext, key.Recipient())
	if e != nil {
		return e
	}
	if _, e = out.Write(data); e != nil {
		return e
	}
	return out.Close()
}

func (v *Vault) Restore(ciphertext io.Reader, identity []byte) error {
	key, e := age.ParseX25519Identity(strings.TrimSpace(string(identity)))
	if e != nil {
		return domain.ErrInvalid
	}
	r, e := age.Decrypt(ciphertext, key)
	if e != nil {
		return domain.ErrInvalid
	}
	// Read through authenticated EOF before opening the import transaction.
	data, e := io.ReadAll(io.LimitReader(r, MaxSnapshot+1))
	defer clear(data)
	if e != nil || len(data) > MaxSnapshot {
		return domain.ErrInvalid
	}
	return v.Import(data)
}

func (v *Vault) Import(data []byte) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.db == nil {
		return domain.ErrLocked
	}
	if len(data) > MaxSnapshot || !utf8.Valid(data) {
		return domain.ErrInvalid
	}
	var s snapshot
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if dec.Decode(&s) != nil || dec.Decode(new(any)) != io.EOF || !s.valid() {
		return domain.ErrInvalid
	}
	return v.write(func(tx *sql.Tx) error {
		var used bool
		if e := tx.QueryRow("select exists(select 1 from records) or exists(select 1 from connections) or exists(select 1 from events) or exists(select 1 from note_sources) or exists(select 1 from note_checkpoints) or exists(select 1 from archives)").Scan(&used); e != nil {
			return e
		}
		if used {
			return domain.ErrConflict
		}
		if _, e := tx.Exec("delete from spaces"); e != nil {
			return e
		}
		for _, space := range s.Spaces {
			if _, e := tx.Exec("insert into spaces values(?)", space); e != nil {
				return e
			}
		}
		for _, m := range s.Records {
			m.ID = rand.Text()
			if _, e := tx.Exec("insert into records values(?,?,?,?,?,?)", m.ID, m.Space, len(m.History), m.Kind, m.Key, m.Expires); e != nil {
				return domain.ErrInvalid
			}
			for i, r := range m.History {
				if _, e := tx.Exec("insert into revisions values(?,?,?,?,?)", m.ID, i+1, r.Text, r.Updated, r.Source); e != nil {
					return e
				}
			}
		}
		return v.audit(tx, "owner", "import", "private", "")
	})
}
