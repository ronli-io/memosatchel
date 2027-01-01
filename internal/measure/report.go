// Package measure drives synthetic end-to-end MCP timing runs.
package measure

import (
	"fmt"
	"io"
	"math/rand/v2"
	"slices"
	"strconv"
	"time"
)

const seed = 20261231

type request struct {
	client int
	op     string
	query  string
}

// Each group of ten calls has a fixed mix and random order. Index 0 is the proposer.
// Fixture IDs 0..7 are hidden and readers own the remaining IDs modulo 4.
func schedule(n int) []request {
	rng := rand.New(rand.NewPCG(seed, uint64(n)))
	jobs := make([]request, n)
	for i := range jobs {
		op := [...]string{"propose", "warehouse", "warehouse", "warehouse", "item", "item", "hybrid", "absent", "expiredonly", "revokedonly"}[i%10]
		client := 1 + rng.IntN(4)
		query := op
		switch op {
		case "item", "hybrid":
			id := 8 + rng.IntN(9992)
			client = 1 + id%4
			query = "item" + strconv.Itoa(id)
			if op == "hybrid" {
				query = "Where is depot " + query + "?"
			}
		case "propose":
			client = 0
		}
		jobs[i] = request{client, op, query}
		if i%10 == 9 {
			rng.Shuffle(10, func(a, b int) { jobs[i-a], jobs[i-b] = jobs[i-b], jobs[i-a] })
		}
	}
	return jobs
}

// Nearest-rank percentiles over successful calls. Consumes the sample.
func percentiles(sample []time.Duration) (time.Duration, time.Duration, time.Duration) {
	if len(sample) == 0 {
		return 0, 0, 0
	}
	slices.Sort(sample)
	at := func(p int) time.Duration { return sample[(p*len(sample)-1)/100] }
	return at(50), at(95), at(99)
}

// Each recall contributes to the aggregate and one query class. Count a
// failed request only once, including when it is also in a subset.
func reportBatch(out io.Writer, phase string, jobs []request, results []sample) int {
	type stats struct {
		durations []time.Duration
		failed    int
	}
	var recall, propose, hybrid, common, unique, miss stats
	add := func(group *stats, s sample) {
		if s.ok {
			group.durations = append(group.durations, s.elapsed)
		} else {
			group.failed++
		}
	}
	for i, s := range results {
		if jobs[i].op == "propose" {
			add(&propose, s)
			continue
		}
		add(&recall, s)
		switch jobs[i].op {
		case "warehouse":
			add(&common, s)
		case "item":
			add(&unique, s)
		case "hybrid":
			add(&hybrid, s)
		default:
			add(&miss, s)
		}
	}
	for _, group := range []struct {
		name  string
		stats *stats
	}{
		{"recall", &recall}, {"propose", &propose}, {"hybrid", &hybrid}, {"common", &common}, {"unique", &unique}, {"miss", &miss},
	} {
		d := group.stats.durations
		failed := group.stats.failed
		p50, p95, p99 := percentiles(d)
		fmt.Fprintf(out, "%s %s calls=%d errors=%d p50=%s p95=%s p99=%s\n", phase, group.name, len(d)+failed, failed, p50, p95, p99)
	}
	return recall.failed + propose.failed
}
