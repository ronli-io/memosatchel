package app

import (
	"crypto/rand"
	"os"
	"strconv"
	"sync"
	"testing"

	"github.com/ronli-io/memosatchel/internal/domain"
)

func TestMixedRecallCheck(t *testing.T) {
	item := domain.Item{ID: "8", Text: "warehouse item8", Revision: 1}
	single := domain.Result{Items: []domain.Item{item}}
	for _, tc := range []struct {
		name   string
		reader int
		got    domain.Result
		want   bool
	}{
		{"approved", 0, single, true},
		{"wrong reader", 1, single, false},
		{"unexpected truncation", 0, domain.Result{Items: single.Items, Truncated: true}, false},
		{"missing", 0, domain.Result{}, false},
		{"changed wording", 0, domain.Result{Items: []domain.Item{{ID: "8", Text: "private", Revision: 1}}}, false},
	} {
		if validMixedRecall(tc.got, tc.reader, 1, "8") != tc.want {
			t.Error(tc.name)
		}
	}
}

func validMixedRecall(got domain.Result, reader, count int, id string) bool {
	if len(got.Items) != count || got.Truncated != (count == 5) {
		return false
	}
	seen := make(map[string]bool, count)
	for _, item := range got.Items {
		n, err := strconv.Atoi(item.ID)
		if err != nil || n < 8 || n >= 10000 || strconv.Itoa(n) != item.ID || seen[item.ID] || n%4 != reader || item.Revision != 1 ||
			item.Text != "warehouse item"+item.ID || (id != "" && item.ID != id) {
			return false
		}
		seen[item.ID] = true
	}
	return true
}

// Profile contention with the nine recall calls per ten in the MCP workload.
// Keep authorization and durable audit writes. Exclude proposals and transport.
func BenchmarkMixedVaultRecall(b *testing.B) {
	for _, workers := range []int{1, 8} {
		b.Run("workers_"+strconv.Itoa(workers), func(b *testing.B) {
			dir := b.TempDir()
			if err := os.Chmod(dir, 0700); err != nil {
				b.Fatal("fixture permissions")
			}
			v := New(dir)
			v.fixture = true
			key := make([]byte, 32)
			rand.Read(key)
			defer clear(key)
			if v.Unlock(key, true) != nil {
				b.Fatal("fixture unlock")
			}
			defer v.Lock()
			if v.seedFixture() != nil {
				b.Fatal("fixture seed")
			}
			var readers []*Binding
			for _, id := range []string{"B", "C", "D", "E"} {
				reader, err := v.Bind(id)
				if err != nil {
					b.Fatal("fixture reader")
				}
				readers = append(readers, reader)
			}
			var wg sync.WaitGroup
			b.ResetTimer()
			for worker := range workers {
				wg.Go(func() {
					for i := worker; i < b.N; i += workers {
						reader := i % 4
						query := [...]string{"warehouse", "item", "absent", "warehouse", "expiredonly", "hybrid", "warehouse", "revokedonly", "item"}[i%9]
						count, id := 0, ""
						switch query {
						case "warehouse":
							count = 5
						case "item", "hybrid":
							count, id = 1, strconv.Itoa(8+i%9992)
							if query == "hybrid" {
								query = "Where is depot item" + id + "?"
							} else {
								query = "item" + id
							}
						}
						got, err := v.Recall(readers[reader].token, domain.Recall{Query: query})
						if err != nil || !validMixedRecall(got, reader, count, id) {
							b.Error("unexpected mixed recall result")
							return
						}
					}
				})
			}
			wg.Wait()
			b.StopTimer()
		})
	}
}
