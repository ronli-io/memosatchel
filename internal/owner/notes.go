package owner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

const missingScope = "Missing counts only cover items added or updated under schema 5."

type notePrompt struct {
	path    string
	preview app.NotesPreview
}

func readNotes(path string) ([]byte, error) {
	return readPrivateFile(path, ".msnotes", domain.MaxNotesBytes)
}

func readPrivateFile(path, suffix string, limit int64) ([]byte, error) {
	if !filepath.IsAbs(path) || !strings.HasSuffix(path, suffix) {
		return nil, domain.ErrInvalid
	}
	info, e := os.Lstat(path)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > limit {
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
	data, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil || int64(len(data)) != opened.Size() || int64(len(data)) > limit {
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
	fmt.Fprintf(&out, "checkpoint=%d rows=%d new=%d updates=%d rejected=%d duplicates=%d conflicts=%d stale=%d gaps=%d suppressed=%d missing=%d resolved=%d archive=off\n",
		p.Generation, p.Rows(), p.New, p.Update, p.Rejected, p.Duplicates, p.Conflicts, p.Stale, p.Gaps, p.Suppressed, p.Missing, p.Resolved)
	fmt.Fprintf(&out, "Rough local estimate %d ms. Manual rescan only. Skipped rows remain unsynced. Missing items stay in the vault. The plaintext file stays on disk.", estimateMillis(p))
	out.WriteString("\n" + missingScope)
	if p.Conflicts > 0 {
		out.WriteString("\nUse review-notes with the same space, source and file to compare conflicts.")
	}
	if p.Update > 0 {
		out.WriteString("\nUpdates clear existing sharing grants. Review the input before confirming.")
	}
	if p.New+p.Update > 0 {
		c.notes = &notePrompt{path, p}
		out.WriteString("\nType ingest-confirm next to save new and updated rows privately, or ingest-cancel.")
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
	return fmt.Sprintf("Imported %d new and updated %d private records. No grants created.", prompt.preview.New, prompt.preview.Update), nil
}

// Allow one full validation pass even if only one row will be written.
// Budget 0.1 ms per row, rounded up to ten milliseconds.
func estimateMillis(p app.NotesPreview) int {
	if p.New+p.Update == 0 {
		return 0
	}
	rows := p.Rows()
	return (rows + 99) / 100 * 10
}

type forgetPrompt struct{ space, source, id string }

func (c *console) notesStatus(space, source string) (string, error) {
	status, e := c.vault.NotesStatus(space, source)
	if e != nil {
		return "", e
	}
	if status.Generation == 0 {
		return "No checkpoint for this source.", nil
	}
	return fmt.Sprintf("Last successful write for %s in %s at %s. checkpoint=%d new=%d updates=%d skipped=%d missing=%d. Manual scans only.", source, space, time.Unix(status.Committed, 0).UTC().Format(time.RFC3339), status.Generation, status.Added, status.Updated, status.Skipped, status.Missing) + " " + missingScope, nil
}
