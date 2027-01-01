//go:build !cgo || (!darwin && (!linux || !libsecret))

package owner

import "errors"

var errKeyStore = errors.New("local key storage unavailable in this build")

func addKey(string, []byte) error { return errKeyStore }

func readKey(string, []byte) error { return errKeyStore }

func removeKey(string) error { return errKeyStore }
