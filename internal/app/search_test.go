package app

import (
	"crypto/rand"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func searchVault(t *testing.T) (*Vault, string) {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	key := make([]byte, 32)
	rand.Read(key)
	v := New(dir)
	v.clock = func() time.Time { return time.Unix(100, 0) }
	if e := v.Unlock(key, true); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(v.Lock)
	token, e := os.ReadFile(filepath.Join(dir, "B.token"))
	if e != nil {
		t.Fatal(e)
	}
	return v, string(token)
}

func seedSearch(t *testing.T, v *Vault, id, space, who, text, labels string, pin bool) {
	t.Helper()
	if e := v.write(func(tx *sql.Tx) error { return v.insert(tx, id, space, "privatecanary") }); e != nil {
		t.Fatal(e)
	}
	if who != "" {
		if e := v.ShareLabels(id, 1, who, text, 0, pin, labels); e != nil {
			t.Fatal(e)
		}
	}
}

func TestSearchScopeAndRanking(t *testing.T) {
	v, b := searchVault(t)
	seedSearch(t, v, "exact", "Inventory", "B", "Confirm all bin transfers at destination.", "cross-dock moving", false)
	seedSearch(t, v, "keyword", "Inventory", "B", "Cross dock, cross dock.", "", false)
	seedSearch(t, v, "pin", "Inventory", "B", "Service overview.", "", true)
	seedSearch(t, v, "expired", "Inventory", "B", "Protected stock.", "old", true)
	seedSearch(t, v, "foreign", "Other", "C", "Protected stock.", "old", true)
	for _, stmt := range []string{
		"update records set fact_key='privatekey' where id='exact'",
		"update records set expires=100 where id='expired'",
		"insert into ftsB select id,body,'stale' from grants where id='exact'",
	} {
		if _, e := v.db.Exec(stmt); e != nil {
			t.Fatal(e)
		}
	}
	for _, tc := range []struct {
		q, mode, want string
		count         int
	}{
		{"CROSS-DOCK", "", "exact", 2},
		{"What are the bin transfers?", "", "exact", 1},
		{"moving destination", "", "exact", 1},
		{"moving", "resume", "pin", 2},
		{"missing", "resume", "pin", 1},
		{"moving OR overview", "", "", 0},
		{"privatecanary", "", "", 0},
		{"privatekey", "", "", 0},
		{"old", "", "", 0},
		{"protected", "", "", 0},
		{"stale", "", "", 0},
	} {
		t.Run(tc.q+"_"+tc.mode, func(t *testing.T) {
			result, e := v.Recall(b, domain.Recall{Query: tc.q, Mode: tc.mode})
			if e != nil || result.Truncated || len(result.Items) != tc.count || tc.count > 0 && result.Items[0].ID != tc.want {
				t.Errorf("wrong rank or scope, count=%d error=%v", len(result.Items), e)
			}
		})
	}
}

func TestResumeExpiryAcrossPasses(t *testing.T) {
	v, token := searchVault(t)
	seedSearch(t, v, "overview", "Inventory", "B", "Short briefing", "", true)
	seedSearch(t, v, "record", "Inventory", "B", "Shipping policy", "", false)
	if _, e := v.db.Exec("update grants set expires=101 where id='overview'"); e != nil {
		t.Fatal(e)
	}
	var ticks int
	v.clock = func() time.Time {
		ticks++
		// The overview is visible during the initial pin selection only.
		if ticks <= 4 {
			return time.Unix(100, 0)
		}
		return time.Unix(101, 0)
	}
	got, e := v.Recall(token, domain.Recall{Mode: "resume", Query: "shipping"})
	if e != nil || len(got.Items) != 1 || got.Items[0].ID != "record" {
		t.Fatal("expired overview was served")
	}
}
