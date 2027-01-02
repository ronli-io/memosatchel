package app

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Only model operations cross this socket. The owner uses Vault directly.
type request struct {
	Token, Operation, ScopeID string
	Query                     domain.Recall
	Input                     domain.Proposal
}

type response struct {
	Read, Write bool
	Result      domain.Result
	Receipt     domain.Receipt
	Error       string
}

var codes = []error{domain.ErrLocked, domain.ErrDenied, domain.ErrConflict, domain.ErrRateLimit, domain.ErrInvalid}

func (v *Vault) dispatch(r request) (out response) {
	var e error
	switch r.Operation {
	case "scope":
		v.mu.Lock()
		defer v.mu.Unlock()
		e = v.write(func(tx *sql.Tx) error {
			c, e := lookup(tx, "token", r.Token)
			if e != nil {
				return e
			}
			if c.ID != r.ScopeID {
				return domain.ErrDenied
			}
			now := v.clock().Unix()
			out.Read = c.Allows("recall", now)
			out.Write = c.Allows("propose", now)
			if !out.Read && !out.Write {
				return domain.ErrDenied
			}
			return nil
		})
	case "recall":
		out.Result, e = v.Recall(r.Token, r.Query)
	case "device-propose":
		v.mu.Lock()
		defer v.mu.Unlock()
		out.Receipt, e = v.propose(r.Token, r.Input, manualReview)
	case "propose":
		out.Receipt, e = v.Propose(r.Token, r.Input)
	default:
		e = domain.ErrDenied
	}
	if e != nil {
		out = response{Error: domain.ErrUnavailable.Error()}
		for _, code := range codes {
			if errors.Is(e, code) {
				out.Error = code.Error()
			}
		}
	}
	return
}

func removeSameSocket(path string, expected os.FileInfo) error {
	actual, err := os.Lstat(path)
	if err != nil || actual.Mode().Type() != os.ModeSocket || !os.SameFile(actual, expected) {
		return domain.ErrDenied
	}
	return os.Remove(path)
}

func (v *Vault) Listen() (func(), error) {
	path := filepath.Join(v.dir, "vault.sock")
	info, e := os.Lstat(v.dir)
	if e != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
		return nil, domain.ErrDenied
	}
	release, e := reserveSocket(v.dir, path, info)
	if e != nil {
		return nil, e
	}
	l, e := net.ListenUnix("unix", &net.UnixAddr{Name: path, Net: "unix"})
	if e != nil {
		release()
		return nil, e
	}
	l.SetUnlinkOnClose(false)
	node, e := os.Lstat(path)
	if e != nil || node.Mode().Type() != os.ModeSocket {
		l.Close()
		release()
		return nil, domain.ErrDenied
	}
	if e = os.Chmod(path, 0600); e != nil {
		l.Close()
		removeSameSocket(path, node)
		release()
		return nil, e
	}
	capacity := make(chan struct{}, 32)
	go func() {
		defer runtime.KeepAlive(release)
		for {
			c, e := l.Accept()
			if e != nil {
				return
			}
			select {
			case capacity <- struct{}{}:
			default:
				c.Close()
				continue
			}
			go func() {
				defer func() { c.Close(); <-capacity }()
				c.SetDeadline(time.Now().Add(10 * time.Second))
				var r request
				dec := json.NewDecoder(io.LimitReader(c, 64<<10))
				dec.DisallowUnknownFields()
				if dec.Decode(&r) == nil {
					json.NewEncoder(c).Encode(v.dispatch(r))
				}
			}()
		}
	}()
	return sync.OnceFunc(func() {
		l.Close()
		v.Lock()
		removeSameSocket(path, node)
		release()
	}), nil
}

type Bridge struct{ socket, token string }

func Connect(ctx context.Context, dir, id string) (Bridge, bool, bool, error) {
	token, e := readCredential(dir, id)
	if e != nil {
		return Bridge{}, false, false, e
	}
	b := Bridge{filepath.Join(dir, "vault.sock"), token}
	r, e := b.call(ctx, request{Operation: "scope", ScopeID: id})
	return b, r.Read, r.Write, e
}

func (b Bridge) call(ctx context.Context, r request) (response, error) {
	var d net.Dialer
	var out response
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	c, e := d.DialContext(ctx, "unix", b.socket)
	if e != nil {
		return out, domain.ErrUnavailable
	}
	defer c.Close()
	deadline, _ := ctx.Deadline()
	c.SetDeadline(deadline)
	r.Token = b.token
	if json.NewEncoder(c).Encode(r) != nil || json.NewDecoder(io.LimitReader(c, 64<<10)).Decode(&out) != nil {
		return response{}, domain.ErrUnavailable
	}
	if out.Error != "" {
		for _, code := range codes {
			if code.Error() == out.Error {
				return response{}, code
			}
		}
		return response{}, domain.ErrUnavailable
	}
	return out, nil
}

func (b Bridge) Recall(ctx context.Context, q domain.Recall) (domain.Result, error) {
	out, e := b.call(ctx, request{Operation: "recall", Query: q})
	return out.Result, e
}

func (b Bridge) Propose(ctx context.Context, p domain.Proposal) (domain.Receipt, error) {
	out, e := b.call(ctx, request{Operation: "propose", Input: p})
	return out.Receipt, e
}
