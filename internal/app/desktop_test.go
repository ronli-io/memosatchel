package app

import (
	"crypto/rand"
	"fmt"
	"os"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestDesktopOwner(t *testing.T) {
	v := localVault(t, true)
	now := int64(100)
	v.clock = func() time.Time { return time.Unix(now, 0) }
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(v.AddConnection("Reader", "Inventory", "read", 102))
	must(v.AddConnection("Builder", "Inventory", "both", 0))
	id, err := v.AddRecord("Inventory", "decision", "", "Private 10%_off", 0)
	must(err)
	must(v.Share(id, 1, "Reader", "sale", 0, false))
	must(v.Share(id, 1, "Builder", "offer", 101, false))
	for _, tc := range []struct {
		at          int64
		connections int
		recipients  []string
	}{
		{100, 2, []string{"Builder", "Reader"}},
		{101, 2, []string{"Reader"}},
		{102, 1, []string{}},
	} {
		now = tc.at
		page, err := v.Desktop("%_", 0)
		must(err)
		if !slices.Equal(page.Spaces, []string{"Inventory", "Other", "Personal"}) || len(page.Connections) != tc.connections ||
			page.Connections[0] != (DesktopConnection{ID: "Builder", Space: "Inventory", Scope: "both"}) {
			t.Fatal("wrong owner metadata")
		}
		want := DesktopRecord{ID: id, Space: "Inventory", Kind: "decision", Rev: 1, Body: "Private 10%_off", Recipients: tc.recipients}
		if !reflect.DeepEqual(page.Records, []DesktopRecord{want}) {
			t.Fatal("wrong record or recipients")
		}
	}
	must(v.Correct(id, 1, "Revised"))
	must(v.Share(id, 2, "Builder", "offer", 0, false))
	must(v.Revoke("Builder"))
	for _, q := range []string{"%_", "offer", "Private", "' OR 1=1 --"} {
		page, err := v.Desktop(q, 0)
		must(err)
		if len(page.Records) != 0 || len(page.Connections) != 0 {
			t.Fatal("matched stale or shared text or inactive connection")
		}
	}
	page, err := v.Desktop("revised", 0)
	must(err)
	if len(page.Records) != 1 || page.Records[0].Rev != 2 || len(page.Records[0].Recipients) != 0 {
		t.Fatal("wrong current revision")
	}
	if _, err := v.Desktop("", -1); err != domain.ErrInvalid {
		t.Fatal("accepted negative offset")
	}
	v.Lock()
	if page, err := v.Desktop("", 0); err != domain.ErrLocked || !reflect.DeepEqual(page, DesktopPage{}) {
		t.Fatal("locked snapshot disclosed data")
	}
}

func TestDesktopPage(t *testing.T) {
	v := localVault(t, true)
	for n := 0; n < 21; n++ {
		if _, err := v.AddRecord("Inventory", "fact", "", fmt.Sprintf("Item %d", n), 0); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		offset, count int
		more          bool
	}{{0, 20, true}, {1, 20, false}, {20, 1, false}, {21, 0, false}} {
		p, err := v.Desktop("", tc.offset)
		if err != nil || len(p.Records) != tc.count || p.More != tc.more {
			t.Fatalf("wrong page at %d", tc.offset)
		}
		for i, r := range p.Records {
			if r.Body != fmt.Sprintf("Item %d", 20-tc.offset-i) {
				t.Fatal("wrong order")
			}
		}
	}
}

func BenchmarkDesktop(b *testing.B) {
	dir := b.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		b.Fatal(err)
	}
	v := New(dir)
	v.fixture = true
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	if err := v.Unlock(key, true); err != nil {
		b.Fatal(err)
	}
	defer v.Lock()
	if err := v.seedFixture(); err != nil {
		b.Fatal(err)
	}
	for _, tc := range []struct {
		name, query string
		count       int
	}{{"first", "", 20}, {"absent", "absent", 0}} {
		b.Run(tc.name, func(b *testing.B) {
			for b.Loop() {
				page, err := v.Desktop(tc.query, 0)
				if err != nil || len(page.Records) != tc.count || page.More != (tc.count == 20) {
					b.Fatal("wrong desktop page")
				}
			}
		})
	}
}

func TestDesktopUnsupported(t *testing.T) {
	v := localVault(t, true)
	id, err := v.AddRecord("Inventory", "fact", "", "archive evidence", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = v.db.Exec("insert into unsupported(record_id,rev) values(?,1)", id); err != nil {
		t.Fatal(err)
	}
	p, err := v.Desktop("", 0)
	if err != nil || len(p.Records) != 1 || !p.Records[0].Unsupported {
		t.Fatal("missing evidence warning")
	}
}
