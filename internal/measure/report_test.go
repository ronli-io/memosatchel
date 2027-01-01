package measure

import (
	"testing"
	"time"
)

func TestNearestRank(t *testing.T) {
	for _, tc := range []struct {
		name          string
		sample        []time.Duration
		p50, p95, p99 time.Duration
	}{
		{"empty", nil, 0, 0, 0},
		{"one", []time.Duration{7}, 7, 7, 7},
		{"even", []time.Duration{12, 11, 10, 9, 8, 7, 6, 5, 4, 3, 2, 1, 13, 14, 15, 16, 17, 18, 19, 20}, 10, 19, 20},
		{"odd", []time.Duration{4, 3, 7}, 4, 7, 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b, c := percentiles(tc.sample)
			if a != tc.p50 || b != tc.p95 || c != tc.p99 {
				t.Fatalf("got %d %d %d", a, b, c)
			}
		})
	}
}

func TestSchedule(t *testing.T) {
	for _, size := range []int{500, 10000} {
		a, b := schedule(size), schedule(size)
		counts := map[string]int{}
		for i, j := range a {
			if j != b[i] {
				t.Fatal("non-repeatable schedule")
			}
			if j.op == "propose" && j.client != 0 || j.op != "propose" && (j.client < 1 || j.client > 4) {
				t.Fatal("wrong audience")
			}
			counts[j.op]++
		}
		for op, pct := range map[string]int{"propose": 10, "warehouse": 30, "item": 20, "hybrid": 10, "absent": 10, "expiredonly": 10, "revokedonly": 10} {
			if counts[op] != size*pct/100 {
				t.Errorf("unexpected %s count %d", op, counts[op])
			}
		}
	}
}
