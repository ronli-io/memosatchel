package app

import (
	"crypto/rand"
	"os"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

// Isolate the vault portion of the stdio workload. Keep the durable audit,
// rotate all four readers and check the expected response on every call.
func BenchmarkVaultRecall(b *testing.B) {
	benchmarkVaultRecall(b, false)
}

// Measure the extra strict query when a mismatched posting wins exact-label
// priority for every reader. Keep this out of the normal healthy workload.
func BenchmarkStaleCommonRecall(b *testing.B) {
	benchmarkVaultRecall(b, true)
}

func benchmarkVaultRecall(b *testing.B, stale bool) {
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
	if stale {
		if _, err := v.db.Exec("update grants set labels='warehouse' where id in ('8','9','10','11')"); err != nil {
			b.Fatal(err)
		}
	}
	var readers []*Binding
	for _, id := range []string{"B", "C", "D", "E"} {
		reader, err := v.Bind(id)
		if err != nil {
			b.Fatal(err)
		}
		readers = append(readers, reader)
	}
	for _, tc := range []struct {
		name, query string
		count       int
	}{
		{"common", "warehouse", 5},
		{"unique", "item", 1},
		{"absent", "absent", 0},
	} {
		if stale && tc.name != "common" {
			continue
		}
		b.Run(tc.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				j := i % len(readers)
				q := tc.query
				if tc.name == "unique" {
					q += []string{"8", "9", "10", "11"}[j]
				}
				got, err := v.Recall(readers[j].token, domain.Recall{Query: q})
				if err != nil || len(got.Items) != tc.count || got.Truncated != (tc.name == "common") {
					b.Fatal("unexpected recall")
				}
				if stale {
					for _, item := range got.Items {
						if item.ID == []string{"8", "9", "10", "11"}[j] {
							b.Fatal("stale grant returned")
						}
					}
				}
			}
		})
	}
}
