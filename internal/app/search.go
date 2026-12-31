package app

import (
	"database/sql"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Only natural questions lose function words. For ordinary keyword searches
// every term is required. Quote each term to keep FTS operators inert.
func searchTerms(query string) (match, exact string) {
	fields := strings.Fields(query)
	if len(fields) > 1 && strings.HasSuffix(query, "?") {
		switch strings.ToLower(fields[0]) {
		case "how", "what", "when", "which", "where", "who", "why":
			var terms []string
			for _, word := range fields[1:] {
				word = strings.TrimSuffix(word, "?")
				switch strings.ToLower(word) {
				case "", "is", "are", "can", "must", "should", "do", "does", "the", "a", "an", "for", "to", "of", "in", "we", "our", "i":
					continue
				}
				terms = append(terms, word)
			}
			if len(terms) > 0 {
				fields = terms
			}
		}
	}
	if len(fields) == 1 {
		exact = fields[0]
	}
	for i, term := range fields {
		fields[i] = `"` + strings.ReplaceAll(term, `"`, `""`) + `"`
	}
	return strings.Join(fields, " AND "), exact
}

type searchCandidate struct {
	item    domain.Item
	grant   domain.Grant
	expires int64
}

// A resume request gets pinned context independently of the keyword query.
// Both passes require the same current grants and authoritative wording.
func (v *Vault) candidates(tx *sql.Tx, c identity, q domain.Recall, pins bool) ([]searchCandidate, error) {
	// The connection ID has already been validated by lookup.
	table := "fts" + c.ID
	// Resolve timestamps after ranking. Common terms may match thousands of
	// authorized records but we need at most six immutable revision rows.
	stmt := `select g.id,g.body,g.rev,(select updated from revisions r where r.id=g.id and r.rev=g.rev),m.space,m.current,g.recipient,g.expires,m.expires
 from ` + table + ` f join grants g on f.id=g.id and f.body=g.body and f.labels=g.labels
 join records m indexed by recall_scope on m.id=g.id
 where g.recipient=? and m.space=? and m.current=g.rev
 and (g.expires=0 or g.expires>?) and (m.expires=0 or m.expires>?)`
	now := v.clock().Unix()
	args := []any{c.ID, c.Space, now, now}
	if pins {
		stmt += " and g.pinned=1 order by g.id limit 6"
	} else {
		if q.Mode == "resume" {
			stmt += " and g.pinned=0"
		}
		match, exact := searchTerms(q.Query)
		stmt += " and " + table + " match ? order by "
		args = append(args, match)
		// Only the recipient's explicitly approved labels participate. Never
		// consult a record's private fact key, even for ordering.
		if exact != "" {
			stmt += `case when g.labels<>'' and instr(' '||lower(g.labels)||' ', ' '||lower(?)||' ')>0 then 0 else 1 end, `
			args = append(args, exact)
		}
		stmt += "rank,g.pinned desc,g.id limit 6"
	}
	rows, err := tx.Query(stmt, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var hits []searchCandidate
	for rows.Next() {
		var hit searchCandidate
		i, g := &hit.item, &hit.grant
		if err = rows.Scan(&i.ID, &i.Text, &i.Revision, &i.UpdatedAt, &g.Space, &g.Current, &g.Recipient, &g.Expires, &hit.expires); err != nil {
			return nil, err
		}
		g.Revision = i.Revision
		i.Source = "owner"
		hits = append(hits, hit)
	}
	return hits, rows.Err()
}
