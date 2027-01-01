package app

import (
	"context"
	"database/sql"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Binding holds the local capability chosen at setup. It cannot follow a
// replacement credential file into a different vault or restored connection.
type Binding struct {
	vault         *Vault
	token         string
	read, propose bool
	expires       time.Time
}

func (v *Vault) Bind(id string) (*Binding, error) {
	_, token, err := v.credential(id)
	if err != nil {
		return nil, err
	}
	return &Binding{vault: v, token: token}, nil
}

func (b *Binding) Scope() (read, propose, paused bool, err error) {
	v := b.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	err = v.write(func(tx *sql.Tx) error {
		c, e := lookup(tx, "token", b.token)
		if e != nil {
			return e
		}
		now := v.clock().Unix()
		paused = c.Paused
		read, propose = c.Allows("recall", now), c.Allows("propose", now)
		if !read && !propose {
			return domain.ErrDenied
		}
		return nil
	})
	return
}

// Scoped implements the MCP backend with the token’s narrower permissions.
func (b Binding) Scoped(read, propose bool, expires time.Time) *Binding {
	b.read, b.propose, b.expires = read, propose, expires
	return &b
}

func (b *Binding) Recall(ctx context.Context, q domain.Recall) (domain.Result, error) {
	v := b.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	if ctx.Err() != nil {
		return domain.Result{}, domain.ErrUnavailable
	}
	if !b.read || !time.Now().Before(b.expires) {
		return domain.Result{}, domain.ErrDenied
	}
	return v.read(b.token, q, "recall")
}

func (b *Binding) Propose(ctx context.Context, p domain.Proposal) (domain.Receipt, error) {
	v := b.vault
	v.mu.Lock()
	defer v.mu.Unlock()
	if ctx.Err() != nil {
		return domain.Receipt{}, domain.ErrUnavailable
	}
	if !time.Now().Before(b.expires) || !b.propose || p.TargetID != "" && !b.read {
		return domain.Receipt{}, domain.ErrDenied
	}
	return v.propose(b.token, p, manualReview)
}
