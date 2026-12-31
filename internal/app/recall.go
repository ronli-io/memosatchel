package app

import (
	"bytes"
	"database/sql"
	"fmt"
	"io"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func (v *Vault) Recall(token string, q domain.Recall) (domain.Result, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.read(token, q, "recall")
}

func (v *Vault) read(token string, q domain.Recall, op string) (domain.Result, error) {
	var out domain.Result
	err := v.write(func(tx *sql.Tx) error {
		c, e := v.authorize(tx, token, "recall")
		if e != nil {
			return e
		}
		if e = q.Validate(); e != nil {
			return e
		}
		parts := strings.Fields(q.Query)
		for i, s := range parts {
			parts[i] = `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
		}
		// Table names derive exclusively from checked connection IDs. No raw FTS syntax.
		table := "fts" + c.ID
		stmt := `select f.id,g.body,g.rev,r.updated,m.space,m.current,g.recipient,g.expires
 from ` + table + ` f join grants g on f.id=g.id and f.body=g.body join records m on m.id=g.id
 join revisions r on r.id=m.id and r.rev=m.current
 where g.recipient=? and m.space=? and m.current=g.rev and (g.expires=0 or g.expires>?)
 and ` + table + ` match ? order by g.pinned * ? desc,rank,g.pinned desc,f.id limit 6`
		rows, e := tx.Query(stmt, c.ID, c.Space, v.clock().Unix(), strings.Join(parts, " AND "), q.Mode == "resume")
		if e != nil {
			return e
		}
		defer rows.Close()
		var items []domain.Item
		for rows.Next() {
			var i domain.Item
			var g domain.Grant
			if e = rows.Scan(&i.ID, &i.Text, &i.Revision, &i.UpdatedAt, &g.Space, &g.Current, &g.Recipient, &g.Expires); e != nil {
				return e
			}
			g.Revision = i.Revision
			i.Source = "owner"
			if g.Visible(c.Connection, c.ID, v.clock().Unix()) {
				items = append(items, i)
			}
		}
		if e = rows.Err(); e != nil {
			return e
		}
		out = domain.Bound(items, q.Limit)
		var versions []string
		for _, i := range out.Items {
			versions = append(versions, fmt.Sprintf("%s@%d", i.ID, i.Revision))
		}
		return v.audit(tx, c.ID, op, "allow", strings.Join(versions, ","))
	})
	if err != nil {
		return domain.Result{}, err
	}
	return out, nil
}

// Brief recomputes permissions and bytes under the same lock as an explicit copy.
func (v *Vault) Brief(token, query string, preview []byte, dest io.Writer) ([]byte, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	r, e := v.read(token, domain.Recall{Query: query}, "preview")
	if e != nil {
		return nil, e
	}
	var b bytes.Buffer
	var ids []string
	for _, i := range r.Items {
		ids = append(ids, fmt.Sprintf("%s@%d", i.ID, i.Revision))
		fmt.Fprintf(&b, "- %s (%s, revision %d)\n", i.Text, i.Source, i.Revision)
	}
	if dest != nil {
		if len(preview) == 0 || !bytes.Equal(preview, b.Bytes()) {
			return nil, domain.ErrConflict
		}
		n, err := dest.Write(b.Bytes())
		if err != nil {
			return nil, err
		}
		if n != b.Len() {
			return nil, io.ErrShortWrite
		}
		e = v.write(func(tx *sql.Tx) error {
			c, e := lookup(tx, "token", token)
			if e != nil {
				return e
			}
			return v.audit(tx, c.ID, "copy", "copied", strings.Join(ids, ","))
		})
	}
	return b.Bytes(), e
}
