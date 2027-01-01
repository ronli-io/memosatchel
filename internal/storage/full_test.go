package storage

import (
	"errors"
	"fmt"
	"testing"

	"github.com/mattn/go-sqlite3"
)

func TestIsFull(t *testing.T) {
	for _, tc := range []struct {
		name string
		err  error
		want bool
	}{
		{"capacity", sqlite3.Error{Code: sqlite3.ErrFull}, true},
		{"wrapped", fmt.Errorf("migration: %w", sqlite3.Error{Code: sqlite3.ErrFull}), true},
		{"io", sqlite3.Error{Code: sqlite3.ErrIoErr}, false},
		{"text", errors.New("database or disk is full"), false},
		{"success", nil, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if IsFull(tc.err) != tc.want {
				t.Fatal("wrong capacity classification")
			}
		})
	}
}
