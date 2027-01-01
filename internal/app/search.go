package app

import (
	"database/sql"
	"strings"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Quote each term to keep FTS operators inert.
func quoteTerm(term string) string { return `"` + strings.ReplaceAll(term, `"`, `""`) + `"` }

type searchPlan struct{ literal, exact, fallback string }

// Only natural questions lose function words.
func questionTerms(query string) []string {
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
				return terms
			}
		}
	}
	return nil
}

func searchTerms(query string) searchPlan {
	var plan searchPlan
	fields := questionTerms(query)
	if fields == nil {
		fields = strings.Fields(query)
	} else {
		plan.fallback = conceptMatch(fields)
	}
	if len(fields) == 1 {
		plan.exact = fields[0]
	}
	for i, term := range fields {
		fields[i] = quoteTerm(term)
	}
	plan.literal = strings.Join(fields, " AND ")
	return plan
}

// Require every concept. Only the fixed vocabulary can add alternatives,
// and only on short questions. Never relax unknown terms or use private keys.
func conceptMatch(terms []string) string {
	if len(terms) > 8 {
		return ""
	}
	groups := make([]string, len(terms))
	changed := false
	for i, term := range terms {
		groups[i] = quoteTerm(term)
		alts := domain.ConceptAlternatives(term)
		if len(alts) == 0 {
			continue
		}
		changed = true
		for _, alt := range alts {
			groups[i] += " OR " + quoteTerm(alt)
		}
		groups[i] = "(" + groups[i] + ")"
	}
	if !changed {
		return ""
	}
	return strings.Join(groups, " AND ")
}

type searchCandidate struct {
	item    domain.Item
	grant   domain.Grant
	expires int64
}

const samePosting = "f.id=g.id and f.body=g.body and f.labels=g.labels"

// An empty match selects only the independent resume pins.
// Both passes require the same current grants and authoritative wording.
func (v *Vault) candidates(tx *sql.Tx, c identity, resume bool, match, exact string) ([]searchCandidate, error) {
	// The connection ID has already been validated by lookup.
	// Keep recipient, space, revision and both expiry checks in the join.
	// Rank by the grant's labels, pins and ID, never by an unchecked copy.
	table := "fts" + c.ID
	// Resolve timestamps after ranking. Common terms may match thousands of
	// authorized records but we need at most six immutable revision rows.
	stmt := `select coalesce(` + samePosting + `,0),g.id,g.body,g.rev,(select updated from revisions r where r.id=g.id and r.rev=g.rev),m.space,m.current,g.recipient,g.expires,m.expires
 from ` + table + ` f join grants g on g.posting=f.rowid
 join records m indexed by recall_scope on m.id=g.id
 where g.recipient=? and m.space=? and m.current=g.rev
 and (g.expires=0 or g.expires>?) and (m.expires=0 or m.expires>?)`
	now := v.clock().Unix()
	args := []any{c.ID, c.Space, now, now}
	order := ""
	if match == "" {
		if !resume {
			return nil, domain.ErrInvalid
		}
		stmt += " and g.pinned=1"
		order = " order by g.id limit 6"
	} else {
		if resume {
			stmt += " and g.pinned=0"
		}
		stmt += " and " + table + " match ?"
		order = " order by "
		args = append(args, match)
		// Only the recipient's explicitly approved labels participate. Never
		// consult a record's private fact key, even for ordering.
		if exact != "" {
			order += `case when g.labels<>'' and instr(' '||lower(g.labels)||' ', ' '||lower(?)||' ')>0 then 0 else 1 end, `
			args = append(args, exact)
		}
		order += "rank,g.pinned desc,g.id limit 6"
	}
	// SQLite can defer reading FTS content for rows outside the top six.
	// If the entire page (including lookahead) agrees with its grants,
	// filtering stale postings cannot change that prefix. Otherwise discard
	// it and filter before limiting, in the same transaction at the same time.
	if match != "" {
		hits, stale, err := scanPage(tx, stmt+order, args)
		if err != nil || !stale {
			return hits, err
		}
	}
	hits, stale, err := scanPage(tx, stmt+" and "+samePosting+order, args)
	if stale {
		return nil, domain.ErrUnavailable
	}
	return hits, err
}

func scanPage(tx *sql.Tx, stmt string, args []any) ([]searchCandidate, bool, error) {
	rows, err := tx.Query(stmt, args...)
	if err != nil {
		return nil, false, err
	}
	defer rows.Close()
	var hits []searchCandidate
	for rows.Next() {
		var hit searchCandidate
		i, g := &hit.item, &hit.grant
		var aligned bool
		if err = rows.Scan(&aligned, &i.ID, &i.Text, &i.Revision, &i.UpdatedAt, &g.Space, &g.Current, &g.Recipient, &g.Expires, &hit.expires); err != nil {
			return nil, false, err
		}
		if !aligned {
			return nil, true, rows.Close()
		}
		g.Revision = i.Revision
		i.Source = "owner"
		hits = append(hits, hit)
	}
	return hits, false, rows.Err()
}
