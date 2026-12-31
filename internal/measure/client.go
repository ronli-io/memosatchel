package measure

import (
	"context"
	"fmt"
	"io"
	"strconv"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func valid(op string, result *mcp.CallToolResult) bool {
	if result == nil || result.IsError {
		return false
	}
	data, _ := result.StructuredContent.(map[string]any)
	if op == "propose" {
		id, _ := data["proposal_id"].(string)
		return id != "" && data["status"] == "pending"
	}
	items, ok := data["items"].([]any)
	truncated, flag := data["truncated"].(bool)
	if !ok || !flag || len(items) > 5 {
		return false
	}
	switch op {
	case "warehouse":
		return len(items) > 0
	case "item":
		return len(items) == 1 && !truncated
	default:
		return len(items) == 0 && !truncated
	}
}

type sample struct {
	elapsed time.Duration
	ok      bool
}

func call(ctx context.Context, client *mcp.ClientSession, job request, key string) sample {
	params := &mcp.CallToolParams{Name: "memory_recall", Arguments: map[string]any{"query": job.query}}
	if job.op == "propose" {
		params = &mcp.CallToolParams{Name: "memory_propose", Arguments: map[string]any{"text": "Synthetic transfer rule.", "kind": "decision", "idempotency_key": key}}
	}
	start := time.Now()
	result, err := client.CallTool(ctx, params)
	elapsed := time.Since(start)
	return sample{elapsed, err == nil && valid(job.op, result)}
}

func batch(ctx context.Context, out io.Writer, clients []*mcp.ClientSession, workers int, phase string, size int) int {
	jobs := schedule(size)
	results := make([]sample, size)
	queue := make(chan int)
	var wg sync.WaitGroup
	for range workers {
		wg.Go(func() {
			for i := range queue {
				job := jobs[i]
				results[i] = call(ctx, clients[job.client], job, phase+"-"+strconv.Itoa(i))
			}
		})
	}
	for i := range jobs {
		if ctx.Err() != nil {
			break
		}
		queue <- i
	}
	close(queue)
	wg.Wait()

	failures := 0
	for _, op := range []string{"recall", "propose"} {
		var durations []time.Duration
		failed := 0
		for i, v := range results {
			if (jobs[i].op == "propose") != (op == "propose") {
				continue
			}
			if v.ok {
				durations = append(durations, v.elapsed)
			} else {
				failed++
			}
		}
		failures += failed
		p50, p95, p99 := percentiles(durations)
		fmt.Fprintf(out, "%s %s calls=%d errors=%d p50=%s p95=%s p99=%s\n", phase, op, len(durations)+failed, failed, p50, p95, p99)
	}
	return failures
}
