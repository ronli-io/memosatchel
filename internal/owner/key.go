package owner

import (
	"crypto/rand"
	"errors"
	"regexp"
)

const keySize = 32

var accountID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,128}$`)
var errAccount = errors.New("invalid vault identifier")

// NewKey creates a local item without replacing an existing vault key.
// Callers must clear the returned bytes after the vault is closed.
func NewKey(account string) ([]byte, error) {
	if !accountID.MatchString(account) {
		return nil, errAccount
	}
	key := make([]byte, keySize)
	rand.Read(key)
	if err := addKey(account, key); err != nil {
		clear(key)
		return nil, err
	}
	return key, nil
}

// LoadKey never creates replacement keys when access fails.
func LoadKey(account string) ([]byte, error) {
	if !accountID.MatchString(account) {
		return nil, errAccount
	}
	key := make([]byte, keySize)
	if err := readKey(account, key); err != nil {
		clear(key)
		return nil, err
	}
	return key, nil
}

// DeleteKey permanently removes this vault's local key.
func DeleteKey(account string) error {
	if !accountID.MatchString(account) {
		return errAccount
	}
	return removeKey(account)
}
