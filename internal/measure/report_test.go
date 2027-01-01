package measure

import (
	"strings"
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

func TestReportRecallBreakdown(t *testing.T) {
	jobs := schedule(10)
	results := make([]sample, len(jobs))
	for i, job := range jobs {
		results[i] = sample{elapsed: time.Millisecond, ok: job.op != "warehouse" && job.op != "hybrid"}
	}
	var out strings.Builder
	if failures := reportBatch(&out, "trial", jobs, results); failures != 4 {
		t.Fatalf("double counted failures: %d", failures)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	want := []string{"recall calls=9 errors=4", "propose calls=1 errors=0", "hybrid calls=1 errors=1", "common calls=3 errors=3", "unique calls=2 errors=0", "miss calls=3 errors=0"}
	if len(lines) != len(want) {
		t.Fatal("unexpected operation count")
	}
	for i, w := range want {
		if !strings.HasPrefix(lines[i], "trial "+w+" p50=") {
			t.Errorf("unexpected breakdown for %s", w)
		}
	}
}
