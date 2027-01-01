package domain

import "testing"

// M4-03. Revision 7 from the source was stored as local revision 2.
func TestNoteStateClassify(t *testing.T) {
	for _, tc := range []struct {
		name     string
		incoming int
		change   func(*NoteState)
		want     NoteAction
	}{
		{"next", 8, func(s *NoteState) { s.SamePayload = false }, NoteUpdate},
		{"next unchanged body", 8, nil, NoteUpdate},
		{"exact retry", 7, nil, NoteDuplicate},
		{"retry after correction", 7, func(s *NoteState) { s.Current++ }, NoteDuplicate},
		{"rewritten payload", 7, func(s *NoteState) { s.SamePayload = false }, NoteConflict},
		{"rewritten kind", 7, func(s *NoteState) { s.SameKind = false }, NoteConflict},
		{"previous", 6, func(s *NoteState) { s.SameKind = false }, NoteStale},
		{"missing revision", 9, nil, NoteGap},
		{"changed kind", 8, func(s *NoteState) { s.SameKind = false }, NoteConflict},
		{"local correction", 8, func(s *NoteState) { s.Current++ }, NoteConflict},
		{"correction before gap", 10, func(s *NoteState) { s.Current++ }, NoteConflict},
		{"local revision mismatch", 8, func(s *NoteState) { s.Current-- }, NoteConflict},
		{"deleted", 8, func(s *NoteState) { s.Deleted = true; s.Current = 0 }, NoteSuppressed},
		{"deleted before validation", 0, func(s *NoteState) { *s = NoteState{Deleted: true} }, NoteSuppressed},
		{"invalid incoming", 0, nil, NoteConflict},
		{"invalid source", 8, func(s *NoteState) { s.Revision = -1 }, NoteConflict},
		{"invalid checkpoint", 8, func(s *NoteState) { s.LocalRevision = 0 }, NoteConflict},
		{"invalid current", 6, func(s *NoteState) { s.Current = 0 }, NoteConflict},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := NoteState{Revision: 7, LocalRevision: 2, Current: 2, SameKind: true, SamePayload: true}
			if tc.change != nil {
				tc.change(&s)
			}
			if got := s.Classify(tc.incoming); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
