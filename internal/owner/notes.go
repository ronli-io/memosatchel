package owner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

type notePrompt struct {
	path    string
	preview app.NotesPreview
}

func readNotes(path string) ([]byte, error) {
	if !filepath.IsAbs(path) || !strings.HasSuffix(path, ".msnotes") {
		return nil, domain.ErrInvalid
	}
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > domain.MaxNotesBytes {
		return nil, domain.ErrInvalid
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, domain.ErrInvalid
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !os.SameFile(info, opened) || opened.Mode().Perm()&0077 != 0 {
		return nil, domain.ErrInvalid
	}
	data, e := io.ReadAll(io.LimitReader(f, domain.MaxNotesBytes+1))
	if e != nil || int64(len(data)) != opened.Size() || len(data) > domain.MaxNotesBytes {
		clear(data)
		return nil, domain.ErrInvalid
	}
	return data, nil
}

func (c *console) previewNotes(space, source, path string) (string, error) {
	c.preview = nil
	c.query, c.recipient = "", ""
	if !c.vault.Unlocked() {
		return "", domain.ErrLocked
	}
	data, e := readNotes(path)
	if e != nil {
		return "", e
	}
	defer clear(data)
	p, e := c.vault.PreviewNotes(space, source, data)
	if errors.Is(e, domain.ErrInvalid) {
		return "Unsupported notes or destination. Check the v1 format, unique IDs, limits, space and source. Nothing imported.", nil
	}
	if e != nil {
		return "", e
	}
	dates := "none"
	if p.First != "" {
		dates = p.First + " to " + p.Last
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Private notes preview for %s in %s. Valid dates: %s.\n", source, space, dates)
	fmt.Fprintf(&out, "rows=%d new=%d rejected=%d duplicates=%d conflicts=%d suppressed=%d archive=off\n", p.New+p.Rejected+p.Duplicates+p.Conflicts+p.Suppressed, p.New, p.Rejected, p.Duplicates, p.Conflicts, p.Suppressed)
	fmt.Fprintf(&out, "Rough local estimate %d ms. One-time import only. Skipped rows remain unsynced. The plaintext file stays on disk.", estimateMillis(p))
	if p.New > 0 {
		c.notes = &notePrompt{path, p}
		out.WriteString("\nType ingest-confirm next to save only new rows privately, or ingest-cancel.")
	} else {
		out.WriteString(" Nothing to import.")
	}
	return out.String(), nil
}

func (c *console) commitNotes(prompt *notePrompt) (string, error) {
	if prompt == nil || !c.vault.Unlocked() {
		return "", domain.ErrDenied
	}
	data, e := readNotes(prompt.path)
	if e != nil {
		return "", e
	}
	defer clear(data)
	if e = c.vault.CommitNotes(prompt.preview, data); e != nil {
		return "", e
	}
	return fmt.Sprintf("Imported %d private records. No grants created.", prompt.preview.New), nil
}

// Allow one full validation pass even if only one row will be written.
// Budget 0.1 ms per row, rounded up to ten milliseconds.
func estimateMillis(p app.NotesPreview) int {
	if p.New == 0 {
		return 0
	}
	rows := p.New + p.Rejected + p.Duplicates + p.Conflicts + p.Suppressed
	return (rows + 99) / 100 * 10
}
