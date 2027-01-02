package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// DeviceBridge deliberately does not embed Bridge. A paired device may
// submit for manual review but cannot invoke local automatic capture.
type DeviceBridge struct{ local Bridge }

func (b Bridge) devicePin() string {
	digest := sha256.Sum256([]byte(b.token))
	return hex.EncodeToString(digest[:])
}

// DevicePin identifies a live connection's random credential for pairing.
// It is not an authenticator and cannot substitute for transport security.
func DevicePin(ctx context.Context, dir, id string) (string, error) {
	b, _, _, err := Connect(ctx, dir, id)
	if err != nil {
		return "", err
	}
	return b.devicePin(), nil
}

// ConnectDevice pins the same credential used by discovery and subsequent
// calls. Reusing the connection name after restore requires fresh pairing.
func ConnectDevice(ctx context.Context, dir, id, pin string) (DeviceBridge, bool, bool, error) {
	b, read, write, err := Connect(ctx, dir, id)
	if err != nil {
		return DeviceBridge{}, false, false, err
	}
	if pin != b.devicePin() {
		return DeviceBridge{}, false, false, domain.ErrDenied
	}
	return DeviceBridge{local: b}, read, write, nil
}

func (b DeviceBridge) Recall(ctx context.Context, q domain.Recall) (domain.Result, error) {
	return b.local.Recall(ctx, q)
}

func (b DeviceBridge) Propose(ctx context.Context, p domain.Proposal) (domain.Receipt, error) {
	out, err := b.local.call(ctx, request{Operation: "device-propose", Input: p})
	return out.Receipt, err
}
