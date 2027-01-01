// Package domain defines the recipient-facing vault contract and access rules.
package domain

import (
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	ErrInvalid     = errors.New("invalid_input")
	ErrDenied      = errors.New("denied")
	ErrLocked      = errors.New("locked")
	ErrUnavailable = errors.New("unavailable")
	ErrConflict    = errors.New("conflict")
	ErrRateLimit   = errors.New("rate_limit")
)

// Expiry values are exclusive Unix seconds. Zero means no expiry.
type Connection struct {
	Space                  string
	Read, Propose, Revoked bool
	Paused                 bool
	Expires                int64
}

func (c Connection) active(now int64) bool {
	return !c.Revoked && c.Space != "" && (c.Expires == 0 || now < c.Expires)
}

// CanConfigureCapture checks whether the owner can change capture settings
// for this writer, including resuming a paused connection.
func (c Connection) CanConfigureCapture(now int64) bool {
	return c.Propose && c.active(now) && ValidName(c.Space)
}

func (c Connection) Allows(operation string, now int64) bool {
	switch operation {
	case "recall":
		return c.Read && c.active(now)
	case "propose":
		return !c.Paused && c.CanConfigureCapture(now)
	default:
		return false
	}
}

type Grant struct {
	Space, Recipient  string
	Current, Revision int
	Expires           int64
}

// Visible rechecks an individual candidate against the authenticated recipient.
func (g Grant) Visible(c Connection, recipient string, now int64) bool {
	return c.Allows("recall", now) && c.Space == g.Space &&
		recipient != "" && g.Recipient == recipient &&
		g.Revision > 0 && g.Current == g.Revision &&
		(g.Expires == 0 || now < g.Expires)
}

type Recall struct {
	Query string `json:"query"`
	Mode  string `json:"mode,omitempty"`
	Limit int    `json:"limit,omitempty"`
}

type Proposal struct {
	Text             string `json:"text"`
	Kind             string `json:"kind"`
	IdempotencyKey   string `json:"idempotency_key"`
	TargetID         string `json:"target_id,omitempty"`
	ExpectedRevision int    `json:"expected_revision,omitempty"`
}

func validText(s string, maxChars int) bool {
	return utf8.ValidString(s) && !strings.ContainsRune(s, 0) &&
		strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= maxChars
}

const maxItems = 5

// Validate accepts zero values for omitted mode and limit after schema checks.
func (r Recall) Validate() error {
	if !validText(r.Query, 256) || r.Limit < 0 || r.Limit > maxItems ||
		(r.Mode != "" && r.Mode != "search" && r.Mode != "resume") {
		return ErrInvalid
	}
	return nil
}

func (p Proposal) Validate() error {
	if !validText(p.Text, 2000) || !validText(p.IdempotencyKey, 128) || Sensitive(p.Text) || Sensitive(p.IdempotencyKey) || Sensitive(p.TargetID) {
		return ErrInvalid
	}
	if p.TargetID != "" || p.ExpectedRevision != 0 {
		if !validText(p.TargetID, 128) || p.ExpectedRevision < 1 {
			return ErrInvalid
		}
	}
	switch p.Kind {
	case "fact", "preference", "decision", "handoff":
		return nil
	default:
		return ErrInvalid
	}
}

type Receipt struct {
	ProposalID string `json:"proposal_id"`
	Status     string `json:"status"`
}

type Item struct {
	ID        string `json:"id"`
	Text      string `json:"text"`
	Source    string `json:"source"`
	UpdatedAt string `json:"updated_at"`
	Revision  int    `json:"revision"`
}

type Result struct {
	Items     []Item `json:"items"`
	Truncated bool   `json:"truncated"`
}

// Bound takes ranked, authorized items with one lookahead. Measure the JSON
// including escaping and omit whole items to preserve owner-approved wording.
func Bound(items []Item, limit int) Result {
	if limit <= 0 || limit > maxItems {
		limit = maxItems
	}
	n := min(limit, len(items))
	result := Result{Items: make([]Item, n), Truncated: n < len(items)}
	copy(result.Items, items)
	for len(result.Items) > 0 {
		data, err := json.Marshal(result)
		if err == nil && len(data) <= 3*1024 {
			break
		}
		result.Items = result.Items[:len(result.Items)-1]
		result.Truncated = true
	}
	return result
}
