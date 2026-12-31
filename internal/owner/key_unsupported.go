//go:build !darwin || !cgo

package owner

import "errors"

var errKeyStore = errors.New("local key storage requires macOS and cgo")

func addKey(string, []byte) error  { return errKeyStore }
func readKey(string, []byte) error { return errKeyStore }
func removeKey(string) error       { return errKeyStore }
