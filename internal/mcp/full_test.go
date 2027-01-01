package mcp

import (
	"errors"
	"testing"
)

// A failed durable write can accompany a populated result or receipt.
// Report neither, and leave retry decisions to the caller.
func TestDiskFullNoRetry(t *testing.T) {
	for _, tc := range []struct{ tool, args string }{
		{"memory_recall", recallJSON},
		{"memory_propose", proposalJSON},
	} {
		t.Run(tc.tool, func(t *testing.T) {
			v := &fakeVault{err: errors.New("disk full: private-canary")}
			c := connect(t, v, true, true)
			call(t, c, tc.tool, tc.args, true, `{"error":"unavailable"}`)
			if v.calls.Load() != 1 {
				t.Fatal("expected exactly one dispatch on storage failure")
			}
		})
	}
}
