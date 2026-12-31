package app

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestConnectionSetup(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	v := New(dir)
	now := int64(100)
	v.clock = func() time.Time { return time.Unix(now, 0) }
	if err := v.CreateSpace("Billing"); err != domain.ErrLocked {
		t.Fatal("locked space creation")
	}
	if err := v.AddConnection("Planner", "Inventory", "read", 0); err != domain.ErrLocked {
		t.Fatal("locked setup")
	}
	key := make([]byte, 32)
	rand.Read(key)
	if err := v.Unlock(key, true); err != nil {
		t.Fatal(err)
	}
	defer v.Lock()
	if err := v.CreateSpace("Billing"); err != nil {
		t.Fatal(err)
	}
	if err := v.CreateSpace("BILLING"); err != domain.ErrConflict {
		t.Fatal("duplicate project")
	}
	if err := v.CreateSpace("X/../A"); err != domain.ErrInvalid {
		t.Fatal("invalid name")
	}

	for _, tc := range []struct {
		id, space, scope string
		expires          int64
		want             error
	}{
		{"../A", "Inventory", "read", 0, domain.ErrInvalid},
		{"X", "Missing", "read", 0, domain.ErrInvalid},
		{"X", "Inventory", "admin", 0, domain.ErrInvalid},
		{"X", "Inventory", "both", 100, domain.ErrInvalid},
		{"Planner", "Inventory", "both", 101, nil},
		{"PLANNER", "Inventory", "propose", 0, domain.ErrConflict},
		{"Writer", "Billing", "propose", 0, nil},
		{"Reader", "Billing", "read", 0, nil},
	} {
		if err := v.AddConnection(tc.id, tc.space, tc.scope, tc.expires); err != tc.want {
			t.Fatalf("add %s, got %v want %v", tc.id, err, tc.want)
		}
	}
	token := func(id string) string {
		p := filepath.Join(dir, id+".token")
		f, e := os.Stat(p)
		if e != nil || f.Mode().Perm() != 0600 {
			t.Fatal("unsafe mode")
		}
		b, e := os.ReadFile(p)
		if e != nil || len(b) == 0 {
			t.Fatal("missing credential")
		}
		return string(b)
	}
	planner, writer, reader := token("Planner"), token("Writer"), token("Reader")
	if r := v.dispatch(request{Operation: "scope", Token: planner, ScopeID: "Reader"}); r.Error != domain.ErrDenied.Error() {
		t.Fatal("credential swap in bridge")
	}
	if r := v.dispatch(request{Operation: "scope", Token: planner, ScopeID: "Planner"}); r.Error != "" || !r.Read || !r.Write {
		t.Fatal("dynamic scope")
	}
	scope, e := v.TestConnection("Planner")
	if e != nil || scope != "Planner Inventory both expires=101" || strings.Contains(scope, planner) {
		t.Fatal("scope check")
	}
	p := domain.Proposal{Kind: "preference", Text: "synthetic alternative", IdempotencyKey: "billing"}
	if _, e = v.Propose(reader, p); e != domain.ErrDenied {
		t.Fatal("reader proposed")
	}
	r, e := v.Propose(writer, p)
	if e != nil {
		t.Fatal(e)
	}
	id, e := v.Approve(r.ProposalID, "Reader", "billing alternative", 0, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = v.Share(id, 1, "Planner", "wrong project", 0, false); e != domain.ErrDenied {
		t.Fatal("cross-space grant")
	}
	q := domain.Recall{Query: "alternative"}
	if _, e = v.Recall(writer, q); e != domain.ErrDenied {
		t.Fatal("writer read")
	}
	if result, e := v.Recall(reader, q); e != nil || len(result.Items) != 1 {
		t.Fatal("authorized reader missed decision")
	}
	if result, e := v.Recall(planner, q); e != nil || len(result.Items) != 0 || result.Truncated {
		t.Fatal("cross-space disclosure")
	}
	if _, err := v.BriefFor("Reader", "alternative", nil, nil); err != nil {
		t.Fatal("filtered brief", err)
	}
	now++
	if status, err := v.Home(); err != nil || strings.Contains(status, "Planner") || !strings.Contains(status, "Writer") {
		t.Fatal("inactive connection displayed")
	}

	if _, e = v.TestConnection("Planner"); e != domain.ErrDenied {
		t.Fatal("expired scope")
	}
	if _, e = v.Propose(planner, p); e != domain.ErrDenied {
		t.Fatal("expired proposal")
	}
	if e = v.Revoke("Reader"); e != nil {
		t.Fatal(e)
	}
	if _, e = v.Recall(reader, q); e != domain.ErrDenied {
		t.Fatal("revoked credential")
	}
	if _, e = v.TestConnection("Reader"); e != domain.ErrDenied {
		t.Fatal("revoked scope")
	}
	if e = os.WriteFile(filepath.Join(dir, "Reader.token"), []byte(writer), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = v.TestConnection("Reader"); e != domain.ErrDenied {
		t.Fatal("accepted substituted credential")
	}
}

func TestCredentialCollision(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	v := New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if err := v.Unlock(key, true); err != nil {
		t.Fatal(err)
	}
	defer v.Lock()
	path := filepath.Join(dir, "Planner.token")
	if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := v.AddConnection("Planner", "Inventory", "read", 0); err != domain.ErrConflict {
		t.Fatal("existing file was not protected")
	}
	if data, e := os.ReadFile(path); e != nil || string(data) != "synthetic" {
		t.Fatal("existing credential changed")
	}
	if e := os.Remove(path); e != nil {
		t.Fatal(e)
	}
	if e := v.AddConnection("Planner", "Inventory", "read", 0); e != nil {
		t.Fatal("failed transaction leaked database state")
	}
}

func TestCredentialFilePolicy(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "Planner.token")
	if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := readCredential(dir, "Planner"); err != domain.ErrDenied {
		t.Fatal("insecure credential permissions")
	}
	if err := os.Chmod(path, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, filepath.Join(dir, "Alias.token")); err != nil {
		t.Fatal(err)
	}
	if _, err := readCredential(dir, "Alias"); err != domain.ErrDenied {
		t.Fatal("credential symlink")
	}
	if _, err := readCredential(dir, "../Alias"); err != domain.ErrInvalid {
		t.Fatal("bad credential path")
	}
}
