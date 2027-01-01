package app

import (
	"crypto/rand"
	"database/sql"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// Keep a small version of the rehearsal in ordinary CI. A fast upgrade
// may finish between samples, so only the large trials require a journal.
func TestSchemaUpgradeRehearsal(t *testing.T) {
	m := runUpgrade(t, 128, "")
	if m.Before <= 0 || m.After <= 0 || m.Peak < max(m.Before, m.After) || m.Elapsed <= 0 {
		t.Fatal("inconsistent upgrade sample")
	}
}

func BenchmarkSchemaUpgrade(b *testing.B) {
	for _, tc := range []struct {
		name   string
		count  int
		suffix string
	}{
		{"10000", 10_000, ""},
		{"100000", 100_000, ""},
		{"10000-long", 10_000, strings.Repeat(" expanded", 112)},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var elapsed time.Duration
			var largest upgradeDisk
			for range b.N {
				m := runUpgrade(b, tc.count, tc.suffix)
				if m.JournalPeak == 0 {
					b.Fatal("upgrade journal not observed")
				}
				elapsed += m.Elapsed
				if m.Peak > largest.Peak {
					largest = m
				}
			}
			// Elapsed covers only the first unlock, excluding seeding and checks.
			b.ReportMetric(float64(elapsed)/float64(b.N), "ns/op")
			b.ReportMetric(float64(largest.Before), "before-B")
			b.ReportMetric(float64(largest.After), "after-B")
			b.ReportMetric(float64(largest.Peak), "peak-B")
			b.ReportMetric(float64(largest.Peak-largest.Before), "extra-B")
			b.ReportMetric(float64(largest.JournalPeak), "journal-B")
			b.ReportMetric(float64(largest.Samples), "samples")
		})
	}
}

func runUpgrade(t testing.TB, count int, suffix string) upgradeDisk {
	t.Helper()
	dir, err := os.MkdirTemp(t.TempDir(), "upgrade-")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(dir)
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	v := New(dir)
	defer v.Lock()
	seedUpgrade(t, v, key, count, suffix)
	v.Lock()
	m, err := measureUpgradeDisk(dir, func() error { return v.Unlock(key, false) })
	if err != nil {
		t.Fatal(err)
	}
	verifyUpgrade(t, v, count, suffix)
	v.Lock()
	if err := v.Unlock(key, false); err != nil {
		t.Fatal(err)
	}
	verifyUpgrade(t, v, count, suffix)
	return m
}

// Reconstruct the schema 7 grants table only in a fresh, empty test vault.
// Populate it before any schema 8 grants or search entries have been written.
func seedUpgrade(t testing.TB, v *Vault, key []byte, count int, suffix string) {
	t.Helper()
	if count < 4 || count%4 != 0 {
		t.Fatal("invalid fixture size")
	}
	if err := v.CreateEmpty(key); err != nil {
		t.Fatal(err)
	}
	for _, reader := range "BCDE" {
		if err := v.AddConnection(string(reader), "Inventory", "read", 0); err != nil {
			t.Fatal(err)
		}
	}
	err := v.transaction(func(tx *sql.Tx) error {
		if _, err := tx.Exec(`drop table grants;
 create table grants(recipient text, id text, rev integer, expires integer, pinned integer, body text not null,
 labels text not null default '', primary key(recipient,id), foreign key(id,rev) references revisions);
 pragma user_version=7;`); err != nil {
			return err
		}
		if _, err := tx.Exec(`with recursive items(n) as (values(0) union all select n+1 from items where n+1<?)
 insert into records(id,space,current) select 'item'||n,'Inventory',1 from items`, count); err != nil {
			return err
		}
		if _, err := tx.Exec(`insert into revisions(id,rev,body,updated,source)
 select id,1,'private '||id,'2026-12-31T00:00:00Z','owner' from records;
 insert into grants(recipient,id,rev,expires,pinned,body,labels)
 select substr('BCDE',1+cast(substr(id,5) as integer)%4,1),id,1,0,0,'dispatch '||id||?,'warehouse' from records;
 insert into shares select id,rev,recipient,body,labels,1798675200 from grants;`, suffix); err != nil {
			return err
		}
		for _, reader := range "BCDE" {
			if _, err := tx.Exec("insert into fts"+string(reader)+"(id,body,labels) select id,body,labels from grants where recipient=?", string(reader)); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	var version int
	if v.db.QueryRow("pragma user_version").Scan(&version) != nil || version != 7 {
		t.Fatal("missing schema 7 fixture")
	}
	if err := checkLegacyIndexes(v, count); err != nil {
		t.Fatal(err)
	}
}

// An empty old index would silently reduce disk usage because the
// migration rebuilds every reader index from the grants alone.
func checkLegacyIndexes(v *Vault, count int) error {
	for _, ch := range "BCDE" {
		var n int
		if err := v.db.QueryRow("select count(*) from fts" + string(ch)).Scan(&n); err != nil {
			return err
		}
		if n != count/4 {
			return fmt.Errorf("unexpected legacy index size for reader %c", ch)
		}
	}
	return nil
}

func TestUpgradePreflight(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	v := New(dir)
	defer v.Lock()
	key := make([]byte, 32)
	rand.Read(key)
	defer clear(key)
	seedUpgrade(t, v, key, 8, "")
	if _, err := v.db.Exec("delete from ftsE"); err != nil {
		t.Fatal(err)
	}
	if err := checkLegacyIndexes(v, 8); err == nil {
		t.Fatal("empty legacy index")
	}
}
