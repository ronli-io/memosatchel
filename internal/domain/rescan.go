package domain

// NoteState describes an existing source mapping. Revision is the last
// imported source version. LocalRevision is the vault revision it produced.
// Compare incoming text and date to that revision even after owner edits.
type NoteState struct {
	Revision, LocalRevision, Current int
	Deleted, SameKind, SamePayload   bool
}

type NoteAction string

const (
	NoteDuplicate  NoteAction = "duplicate"
	NoteUpdate     NoteAction = "update"
	NoteStale      NoteAction = "stale"
	NoteGap        NoteAction = "gap"
	NoteConflict   NoteAction = "conflict"
	NoteSuppressed NoteAction = "suppressed"
)

// Classify permits replacement only by the next consecutive source revision
// when the vault record is still at the last imported revision.
func (s NoteState) Classify(incoming int) NoteAction {
	switch {
	case s.Deleted:
		return NoteSuppressed
	case incoming <= 0 || s.Revision <= 0 || s.LocalRevision <= 0 || s.Current <= 0:
		return NoteConflict
	case incoming < s.Revision:
		return NoteStale
	case !s.SameKind:
		return NoteConflict
	case incoming == s.Revision:
		if s.SamePayload {
			return NoteDuplicate
		}
		return NoteConflict
	case s.Current != s.LocalRevision:
		return NoteConflict
	case incoming-s.Revision > 1:
		return NoteGap
	default:
		return NoteUpdate
	}
}
