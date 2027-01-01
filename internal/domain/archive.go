package domain

import (
	"bytes"
	"unicode"
	"unicode/utf8"
)

const MaxArchiveBytes = 1 << 20

// ValidateTranscript requires an explicit expiry within 365 days. Both times
// are Unix seconds. Screen the whole file before accepting any part of it.
func ValidateTranscript(data []byte, now, expires int64) error {
	if now <= 0 || expires <= now || expires-now > 365*24*60*60 {
		return ErrInvalid
	}
	if len(data) > MaxArchiveBytes || !utf8.Valid(data) || len(bytes.TrimSpace(data)) == 0 {
		return ErrInvalid
	}
	if bytes.IndexFunc(data, func(r rune) bool {
		return unicode.IsControl(r) && r != '\n' && r != '\r' && r != '\t'
	}) >= 0 || Sensitive(string(data)) {
		return ErrInvalid
	}
	return nil
}

type ArchiveDisposition string

const (
	ArchiveKeep   ArchiveDisposition = "keep"
	ArchiveFlag   ArchiveDisposition = "flag"
	ArchiveDelete ArchiveDisposition = "delete"
)

// ArchiveEffect applies only when removing the final source for the current
// revision. A stale link must never delete a later correction.
func ArchiveEffect(linkedRevision, current, remainingSources int, deleteFacts bool) ArchiveDisposition {
	if linkedRevision <= 0 || linkedRevision != current || remainingSources != 0 {
		return ArchiveKeep
	}
	if deleteFacts {
		return ArchiveDelete
	}
	return ArchiveFlag
}
