package measure

import (
	"context"
	"encoding/json"
	"io"
	"regexp"
	"strconv"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/domain"
)

// The local adapter sends exactly one text block with the same closed
// JSON struct. Re-encode the validated fields in wire order to catch extra
// content, duplicate keys and discrepancies between the two representations.
func validResponse(job request, result *mcp.CallToolResult) bool {
	if !valid(job, result) || len(result.Content) != 1 {
		return false
	}
	text, ok := result.Content[0].(*mcp.TextContent)
	if !ok || text == nil || len(text.Meta) != 0 || text.Annotations != nil {
		return false
	}
	var reply any = new(domain.Result)
	if job.op == "propose" {
		reply = new(domain.Receipt)
	}
	data, err := json.Marshal(result.StructuredContent)
	if err != nil || json.Unmarshal(data, reply) != nil {
		return false
	}
	expected, err := json.Marshal(reply)
	return err == nil && text.Text == string(expected)
}

// The fixture generates IDs with crypto/rand.Text in the pinned Go toolchain.
var fixtureProposalID = regexp.MustCompile(`^[A-Z2-7]{26}$`)

func valid(job request, result *mcp.CallToolResult) bool {
	op := job.op
	if result == nil || result.IsError || len(result.InputRequests) != 0 {
		return false
	}
	// The SDK annotates modern responses with the local server identity.
	if len(result.Meta) > 0 {
		info, _ := result.Meta[mcp.MetaKeyServerInfo].(map[string]any)
		if len(result.Meta) != 1 || len(info) != 2 || info["name"] != "memosatchel" || info["version"] != "0.1.0-dev" {
			return false
		}
	}
	data, _ := result.StructuredContent.(map[string]any)
	if len(data) != 2 {
		return false
	}
	if op == "propose" {
		id, _ := data["proposal_id"].(string)
		return fixtureProposalID.MatchString(id) && data["status"] == "pending"
	}
	items, ok := data["items"].([]any)
	truncated, flag := data["truncated"].(bool)
	if !ok || !flag || len(items) > 5 {
		return false
	}
	if job.client < 1 || job.client > 4 {
		return false
	}
	switch op {
	case "warehouse":
		if len(items) != 5 || !truncated {
			return false
		}
	case "item", "hybrid":
		if len(items) != 1 || truncated {
			return false
		}
	case "absent", "expiredonly", "revokedonly":
		return len(items) == 0 && !truncated
	default:
		return false
	}
	// The synthetic fixture partitions live numeric IDs among B through E.
	// Verify every structured item outside the measured transport interval.
	seen := make(map[string]bool, len(items))
	for _, raw := range items {
		hit, _ := raw.(map[string]any)
		id, _ := hit["id"].(string)
		n, err := strconv.Atoi(id)
		if err != nil || n < 8 || n >= 10000 || strconv.Itoa(n) != id || 1+n%4 != job.client || seen[id] {
			return false
		}
		seen[id] = true
		if len(hit) != 5 || hit["text"] != "warehouse item"+id || hit["source"] != "owner" || hit["revision"] != json.Number("1") {
			return false
		}
		updated, _ := hit["updated_at"].(string)
		if _, err := time.Parse(time.RFC3339, updated); err != nil {
			return false
		}
		if op == "item" && job.query != "item"+id || op == "hybrid" && job.query != "Where is depot item"+id+"?" {
			return false
		}
	}
	return true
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
	return sample{elapsed, err == nil && validResponse(job, result)}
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

	return reportBatch(out, phase, jobs, results)
}
