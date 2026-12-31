package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/app"
)

// Each client has its own process, SDK session, and stdio server child.
func TestProcess(t *testing.T) {
	role := os.Getenv("MS_TEST_ROLE")
	if role == "" {
		return
	}
	dir, id := os.Getenv("MS_TEST_DIR"), os.Getenv("MS_TEST_ID")
	if role == "server" {
		if run(t.Context(), []string{"stdio", dir, id}) != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestProcess$")
	cmd.Env = append(os.Environ(), "MS_TEST_ROLE=server")
	cmd.Stderr = os.Stderr
	c := mcp.NewClient(&mcp.Implementation{Name: "synthetic", Version: "1"}, &mcp.ClientOptions{Logger: slog.New(slog.DiscardHandler)})
	s, e := c.Connect(t.Context(), &mcp.CommandTransport{Command: cmd}, nil)
	if e != nil {
		os.Exit(3)
	}
	tools, e := s.ListTools(t.Context(), nil)
	if e != nil || len(tools.Tools) != 1 {
		os.Exit(4)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.Encode(tools.Tools[0].Name)
	dec := json.NewDecoder(os.Stdin)
	for {
		var p mcp.CallToolParams
		if dec.Decode(&p) != nil {
			break
		}
		r, e := s.CallTool(t.Context(), &p)
		if e != nil {
			enc.Encode(map[string]string{"error": "protocol"})
			continue
		}
		enc.Encode(r.StructuredContent)
	}
	s.Close()
	os.Exit(0)
}

type client func(string, map[string]any) map[string]any

func launch(t *testing.T, ctx context.Context, dir, id, tool string) client {
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestProcess$")
	cmd.Env = append(os.Environ(), "MS_TEST_ROLE=client", "MS_TEST_DIR="+dir, "MS_TEST_ID="+id)
	var logs bytes.Buffer
	cmd.Stderr = &logs
	in, _ := cmd.StdinPipe()
	out, _ := cmd.StdoutPipe()
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() {
		in.Close()
		if err := cmd.Wait(); err != nil || logs.Len() != 0 {
			t.Log(err, logs.Len())
			t.Error("client failure or unexpected logs")
		}
	})
	dec, enc := json.NewDecoder(out), json.NewEncoder(in)
	var name string
	if dec.Decode(&name) != nil || name != tool {
		t.Fatal("discovery", id)
	}
	return func(name string, args map[string]any) map[string]any {
		t.Helper()
		var data map[string]any
		if enc.Encode(mcp.CallToolParams{Name: name, Arguments: args}) != nil || dec.Decode(&data) != nil {
			t.Fatal("transport")
		}
		return data
	}
}

func TestDemo(t *testing.T) {
	dir, e := os.MkdirTemp("/tmp", "ms-")
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)
	v := app.New(dir)
	key := make([]byte, 32)
	rand.Read(key)
	if e = v.Unlock(key, true); e != nil {
		t.Fatal(e)
	}
	stop, e := v.Listen()
	if e != nil {
		t.Fatal(e)
	}
	t.Cleanup(stop)
	const propose = "memory_propose"
	const recall = "memory_recall"
	a, b := launch(t, ctx, dir, "A", propose), launch(t, ctx, dir, "B", recall)
	p := map[string]any{"kind": "decision", "idempotency_key": "first", "text": "atomic transfer privatepricing"}
	r := a(propose, p)
	pid, _ := r["proposal_id"].(string)
	if pid == "" || a(propose, p)["proposal_id"] != pid || b(propose, p)["error"] == nil {
		t.Fatal("proposal scope/retry")
	}
	p["text"] = "changed"
	if a(propose, p)["error"] != "conflict" {
		t.Fatal("conflict")
	}
	q := map[string]any{"query": "atomic"}
	check := func(want string) {
		t.Helper()
		data := b(recall, q)
		items, ok := data["items"].([]any)
		if !ok || data["truncated"] != false {
			t.Fatal("invalid result")
		}
		if want == "" {
			if len(items) != 0 {
				t.Fatal("leak")
			}
		} else if len(items) != 1 || items[0].(map[string]any)["text"] != want {
			t.Fatal("incorrect wording")
		}
	}
	check("")
	id, e := v.Approve(pid, "B", "atomic transfer", 0, false)
	if e != nil {
		t.Fatal(e)
	}
	check("atomic transfer")
	q["query"] = "privatepricing"
	check("")
	if v.Correct(id, 1, "corrected") != nil {
		t.Fatal("correct")
	}
	q["query"] = "atomic"
	check("")
	if v.Share(id, 2, "B", "atomic update", 0, false) != nil {
		t.Fatal("share")
	}
	check("atomic update")
	v.Lock()
	if b(recall, q)["error"] != "locked" {
		t.Fatal("lock")
	}
	if v.Unlock(key, false) != nil {
		t.Fatal("unlock")
	}
	if v.Revoke("B") != nil || b(recall, q)["error"] != "denied" {
		t.Fatal("revoke")
	}
	t.Log("Inventory handoff, correction, lock and revocation verified")
}
