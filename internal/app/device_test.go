//go:build darwin || linux

package app

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func deviceVault(t *testing.T) *Vault {
	t.Helper()
	v := New(restartDir(t))
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	if err := v.CreateEmpty(key); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.Lock)
	stop, err := v.Listen()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stop)
	return v
}

func TestDevicePolicy(t *testing.T) {
	ctx := t.Context()
	for _, tc := range []struct {
		scope         string
		read, propose bool
	}{{"read", true, false}, {"propose", false, true}, {"both", true, true}} {
		t.Run(tc.scope, func(t *testing.T) {
			v := deviceVault(t)
			if err := v.AddConnection("Planner", "Inventory", tc.scope, 0); err != nil {
				t.Fatal(err)
			}
			pin, err := DevicePin(ctx, v.dir, "Planner")
			token, readErr := readCredential(v.dir, "Planner")
			sum := sha256.Sum256([]byte(token))
			if err != nil || readErr != nil || pin != hex.EncodeToString(sum[:]) {
				t.Fatal("credential binding")
			}
			for _, wrong := range []string{"", pin[1:], strings.Repeat("0", 64), pin + " "} {
				b, r, w, e := ConnectDevice(ctx, v.dir, "Planner", wrong)
				if e != domain.ErrDenied || r || w || b != (DeviceBridge{}) {
					t.Fatal("failed pin returned authority")
				}
			}
			b, r, w, e := ConnectDevice(ctx, v.dir, "Planner", pin)
			if e != nil || r != tc.read || w != tc.propose {
				t.Fatal("wrong device scope")
			}
			query := domain.Recall{Query: "metric"}
			if _, e = b.Recall(ctx, query); (r && e != nil) || (!r && e != domain.ErrDenied) {
				t.Fatal("recall scope")
			}
			if w {
				if e = v.Auto("Planner", true); e != nil {
					t.Fatal(e)
				}
			}
			p := domain.Proposal{Kind: "preference", Text: "Use metric units.", IdempotencyKey: "device"}
			receipt, e := b.Propose(ctx, p)
			if (w && e != nil) || (!w && e != domain.ErrDenied) {
				t.Fatal("proposal scope")
			}
			if w {
				pending, e := v.Inbox()
				if e != nil || len(pending) != 1 || pending[0].ID != receipt.ProposalID {
					t.Fatal("automatic rule bypassed device review")
				}
				if e = v.SetPaused("Planner", true); e != nil {
					t.Fatal(e)
				}
				if _, e = b.Propose(ctx, p); e != domain.ErrDenied {
					t.Fatal("pause ignored")
				}
				if e = v.SetPaused("Planner", false); e != nil {
					t.Fatal(e)
				}
			}
			if e = v.Revoke("Planner"); e != nil {
				t.Fatal(e)
			}
			if _, e = b.Recall(ctx, query); e != domain.ErrDenied {
				t.Fatal("recall after revoke")
			}
			if _, e = b.Propose(ctx, p); e != domain.ErrDenied {
				t.Fatal("proposal after revoke")
			}
			if got, e := DevicePin(ctx, v.dir, "Planner"); e != domain.ErrDenied || got != "" {
				t.Fatal("pin after revoke")
			}
			v.Lock()
			if _, e = b.Recall(ctx, query); e != domain.ErrLocked {
				t.Fatal("recall after lock")
			}
			if _, e = b.Propose(ctx, p); e != domain.ErrLocked {
				t.Fatal("proposal after lock")
			}
			if got, e := DevicePin(ctx, v.dir, "Planner"); e != domain.ErrLocked || got != "" {
				t.Fatal("pin after lock")
			}
		})
	}
}

func TestDeviceRestoreRequiresPairing(t *testing.T) {
	ctx := t.Context()
	src := deviceVault(t)
	if err := src.AddConnection("Reader", "Inventory", "read", 0); err != nil {
		t.Fatal(err)
	}
	pin, err := DevicePin(ctx, src.dir, "Reader")
	if err != nil {
		t.Fatal(err)
	}
	var archive, identity bytes.Buffer
	if err = src.Backup(&archive, &identity); err != nil {
		t.Fatal(err)
	}
	src.Lock()
	dst := deviceVault(t)
	if err = dst.Restore(&archive, identity.Bytes()); err != nil {
		t.Fatal(err)
	}
	if err = dst.AddConnection("Reader", "Inventory", "both", 0); err != nil {
		t.Fatal(err)
	}
	if b, r, w, e := ConnectDevice(ctx, dst.dir, "Reader", pin); e != domain.ErrDenied || r || w || b != (DeviceBridge{}) {
		t.Fatal("restored name inherited device access")
	}
	fresh, err := DevicePin(ctx, dst.dir, "Reader")
	if err != nil || fresh == pin {
		t.Fatal("failed to issue new pin")
	}
	if _, r, w, e := ConnectDevice(ctx, dst.dir, "Reader", fresh); e != nil || !r || !w {
		t.Fatal("new pairing failed")
	}
}
