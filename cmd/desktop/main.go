package main

import "C"

import (
	"encoding/json"
	"errors"
	"sync"

	"github.com/ronli-io/memosatchel/internal/domain"
)

var current session
var serial sync.Mutex

// VaultAction returns a C allocation. Swift releases it immediately after decoding.
//
//export VaultAction
func VaultAction(input *C.char) *C.char {
	serial.Lock()
	defer serial.Unlock()
	var r request
	if json.Unmarshal([]byte(C.GoString(input)), &r) != nil {
		return C.CString(`{"Error":"Invalid request."}`)
	}
	out, err := current.run(r)
	if err != nil {
		reason := "Unavailable. Check access, storage and whether another owner window is open."
		switch {
		case errors.Is(err, domain.ErrConflict):
			reason = "Name already used or item changed. Refresh and try again."
		case errors.Is(err, domain.ErrDenied):
			reason = "Access denied. Check the project and connection permissions."
		case errors.Is(err, domain.ErrInvalid):
			reason = "Check the name or text. Use synthetic data only and avoid credentials."
		}
		out = reply{Error: reason}
	}
	b, err := json.Marshal(out)
	if err != nil {
		return C.CString(`{"Error":"Unavailable."}`)
	}
	return C.CString(string(b))
}

func main() {}
