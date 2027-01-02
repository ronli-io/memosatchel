package main

import "C"

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"github.com/ronli-io/memosatchel/internal/device"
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
	var out reply
	var err error
	if r.Op == "remote" && current.vault == nil {
		if r.Device.Action == "config" {
			var data []byte
			data, err = device.Client(r.Device.Host, r.Device.User, r.Device.Key, r.Device.Hosts)
			out.Text = string(data)
		} else {
			var page device.Result
			page, err = device.Run(context.Background(), r.Device)
			out.Results = &page
		}
	} else {
		out, err = current.run(r)
	}
	if err != nil {
		reason := "Unavailable. Check access, storage and whether another owner window is open."
		switch {
		case r.Op == "remote":
			reason = "Remote action unconfirmed. Check paths, permissions, host trust and vault lock. Check the host inbox before resubmitting."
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
