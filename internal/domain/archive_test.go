package domain

import (
	"bytes"
	"math"
	"testing"
)

func TestValidateTranscript(t *testing.T) {
	const now int64 = 1700000000
	const year = 365 * 24 * 60 * 60
	text := []byte("First line\r\nNext\tline — 終\n")
	for _, tc := range []struct {
		name         string
		data         []byte
		now, expires int64
		want         error
	}{
		{"minimum", []byte("A"), now, now + 1, nil},
		{"maximum retention", text, now, now + year, nil},
		{"maximum bytes", bytes.Repeat([]byte("é"), 1<<19), now, now + 1, nil},
		{"oversize", bytes.Repeat([]byte("A"), (1<<20)+1), now, now + 1, ErrInvalid},
		{"empty", nil, now, now + 1, ErrInvalid},
		{"blank", []byte("\t \n\r\u2003"), now, now + 1, ErrInvalid},
		{"invalid UTF8", []byte{'a', 0xff}, now, now + 1, ErrInvalid},
		{"terminal escape", []byte("\x1b[0m"), now, now + 1, ErrInvalid},
		{"null", []byte("A\x00B"), now, now + 1, ErrInvalid},
		{"unicode control", []byte("A\u009b"), now, now + 1, ErrInvalid},
		{"sensitive", []byte("Example\npassword=synthetic\n"), now, now + 1, ErrInvalid},
		{"missing clock", text, 0, 1, ErrInvalid},
		{"negative clock", text, -1, 1, ErrInvalid},
		{"no retention", text, now, 0, ErrInvalid},
		{"past", text, now, now - 1, ErrInvalid},
		{"expired", text, now, now, ErrInvalid},
		{"too long", text, now, now + year + 1, ErrInvalid},
		{"clock near upper bound", text, math.MaxInt64 - 1, math.MaxInt64, nil},
		{"invalid negative expiry", text, math.MaxInt64, math.MinInt64, ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ValidateTranscript(tc.data, tc.now, tc.expires); got != tc.want {
				t.Fatal("unexpected transcript decision")
			}
		})
	}
}

func TestArchiveEffect(t *testing.T) {
	for _, tc := range []struct {
		name                       string
		linked, current, remaining int
		deleteFacts                bool
		want                       ArchiveDisposition
	}{
		{"remove archive only", 3, 3, 0, false, ArchiveFlag},
		{"remove both", 3, 3, 0, true, ArchiveDelete},
		{"other evidence", 3, 3, 1, true, ArchiveKeep},
		{"other evidence retained", 3, 3, 2, false, ArchiveKeep},
		{"owner correction", 2, 3, 0, true, ArchiveKeep},
		{"old evidence", 2, 3, 0, false, ArchiveKeep},
		{"future link", 4, 3, 0, true, ArchiveKeep},
		{"missing revision", 0, 0, 0, true, ArchiveKeep},
		{"negative revision", -1, -1, 0, true, ArchiveKeep},
		{"invalid count", 3, 3, -1, true, ArchiveKeep},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := ArchiveEffect(tc.linked, tc.current, tc.remaining, tc.deleteFacts); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
