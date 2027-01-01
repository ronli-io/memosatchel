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
		var hits []searchCandidate
		if q.Mode == "resume" {
			hits, e = v.candidates(tx, c, true, "", "")
			if e != nil {
				return e
			}
		}
		// Five results plus one lookahead suffice for the truncation flag.
		if len(hits) < 6 {
			plan := searchTerms(q.Query)
			resume := q.Mode == "resume"
			matches, err := v.candidates(tx, c, resume, plan.literal, plan.exact)
			// A miss may use related words inside the same authorized transaction.
			// Never replace a literal hit, retry an error or repeat resume pins.
			if err == nil && len(matches) == 0 && plan.fallback != "" {
				matches, err = v.candidates(tx, c, resume, plan.fallback, "")
			}
			if err != nil {
				return err
			}
			hits = append(hits, matches...)
		}
		// Recheck both passes at the same instant. A pin or connection
		// can expire while keyword candidates are being ranked.
		now := v.clock().Unix()
		if !c.Allows("recall", now) {
			return domain.ErrDenied
		}
		var items []domain.Item
		for _, hit := range hits {
			if (hit.expires == 0 || now < hit.expires) && hit.grant.Visible(c.Connection, c.ID, now) {
				items = append(items, hit.item)
			}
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
