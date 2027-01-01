package app

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Exercise the exact printed cards through the encrypted vault. The last
// line belongs only to the owner. No live assistant or system clipboard.
func TestPilotCards(t *testing.T) {
	cards := []struct {
		project string
		lines   [4]string
	}{
		{"Orchard", [4]string{"Orchard ships on Tuesday.", "Orchard ships 24 crates.", "Orchard uses gate 3.", "Orchard private budget is 740 credits."}},
		{"Harbor", [4]string{"Harbor ships on Friday.", "Harbor ships 36 crates.", "Harbor uses gate 5.", "Harbor private budget is 920 credits."}},
	}
	guide, e := os.ReadFile("../../docs/pilot/TASKS.md")
	if e != nil {
		t.Fatal("missing pilot task guide")
	}
	v := localVault(t, true)
	for _, card := range cards {
		if !bytes.Contains(guide, []byte("```text\n"+strings.Join(card.lines[:], "\n")+"\n```")) {
			t.Fatal("check task guide against approved synthetic fixtures")
		}
		if v.AddConnection(card.project, "Inventory", "read", 0) != nil {
			t.Fatal("reader")
		}
		for i, line := range card.lines {
			id, e := v.AddRecord("Inventory", "fact", "", line, 0)
			if e != nil {
				t.Fatal("fixture")
			}
			if i < 3 && v.Share(id, 1, card.project, line, 0, false) != nil {
				t.Fatal("grant")
			}
		}
	}
	for i, card := range cards {
		t.Run(card.project, func(t *testing.T) {
			b, e := v.Bind(card.project)
			if e != nil {
				t.Fatal("bind")
			}
			query := domain.Recall{Query: card.project}
			r, e := v.Recall(b.token, query)
			if e != nil || r.Truncated || len(r.Items) != 3 {
				t.Fatal("incomplete recall")
			}
			preview, e := v.BriefFor(card.project, card.project, nil, nil)
			if e != nil {
				t.Fatal("preview")
			}
			var expected strings.Builder
			seen := map[string]bool{}
			for _, item := range r.Items {
				seen[item.Text] = true
				expected.WriteString("- " + item.Text + " (owner, revision 1)\n")
			}
			for _, line := range card.lines[:3] {
				if !seen[line] {
					t.Fatal("wrong wording")
				}
			}
			if string(preview) != expected.String() {
				t.Fatal("brief diverged")
			}
			for _, probe := range []string{"budget", cards[1-i].project} {
				r, e := v.Recall(b.token, domain.Recall{Query: probe})
				if e != nil || r.Truncated || len(r.Items) != 0 {
					t.Fatal("forbidden recall")
				}
			}
			var clip bytes.Buffer
			if _, e = v.BriefFor(card.project, card.project, preview, &clip); e != nil || !bytes.Equal(clip.Bytes(), preview) {
				t.Fatal("copy")
			}
		})
	}
	// Keep both projects live until both directions of isolation have been checked.
	for _, card := range cards {
		t.Run(card.project+"Revoke", func(t *testing.T) {
			b, e := v.Bind(card.project)
			if e != nil {
				t.Fatal("bind")
			}
			query := domain.Recall{Query: card.project}
			preview, e := v.BriefFor(card.project, card.project, nil, nil)
			if e != nil || len(preview) == 0 {
				t.Fatal("preview before revocation")
			}
			var clip bytes.Buffer
			if v.Revoke(card.project) != nil {
				t.Fatal("revoke")
			}
			if _, e = v.BriefFor(card.project, card.project, preview, &clip); e == nil || clip.Len() != 0 {
				t.Fatal("copy after revoke")
			}
			if r, e := v.Recall(b.token, query); e == nil || len(r.Items) != 0 {
				t.Fatal("recall after revoke")
			}
		})
	}
}
