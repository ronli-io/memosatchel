package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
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
	if e != nil {
		os.Exit(4)
	}
	enc := json.NewEncoder(os.Stdout)
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
	}
	enc.Encode(names)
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

func launch(t *testing.T, ctx context.Context, dir, id string, tools ...string) client {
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
	var names []string
	if dec.Decode(&names) != nil {
		t.Fatal("no scope", id)
	}
	slices.Sort(names)
	slices.Sort(tools)
	if !slices.Equal(names, tools) {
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

type demo struct {
	vault *app.Vault
	ctx   context.Context
	dir   string
	key   []byte
	stop  func()
}

func newDemo(t *testing.T) demo {
	t.Helper()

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
	stop = sync.OnceFunc(stop)
	t.Cleanup(stop)
	return demo{v, ctx, dir, key, stop}
}

func TestDemo(t *testing.T) {
	d := newDemo(t)
	v, ctx, dir, key := d.vault, d.ctx, d.dir, d.key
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

// Exercise a real SDK session across owner changes, without reconnecting.
func TestPlannerLifecycle(t *testing.T) {
	d := newDemo(t)
	v := d.vault
	if err := v.AddConnection("Planner", "Inventory", "both", 0); err != nil {
		t.Fatal(err)
	}
	const propose = "memory_propose"
	const recall = "memory_recall"
	planner := launch(t, d.ctx, d.dir, "Planner", propose, recall)
	query := map[string]any{"query": "transfer"}
	check := func(want string) {
		t.Helper()
		result := planner(recall, query)
		items, ok := result["items"].([]any)
		if !ok || result["truncated"] != false {
			t.Fatal("unexpected recall status")
		}
		if want == "" {
			if len(items) != 0 {
				t.Fatal("private data visible")
			}
			return
		}
		if len(items) != 1 {
			t.Fatal("missing or extra result")
		}
		item, ok := items[0].(map[string]any)
		if !ok || item["text"] != want {
			t.Fatal("incorrect shared text")
		}
	}
	base := map[string]any{"kind": "decision", "text": "transfer policy", "idempotency_key": "create"}
	pid, _ := planner(propose, base)["proposal_id"].(string)
	if pid == "" {
		t.Fatal("proposal missing")
	}
	id, e := v.Approve(pid, "", "", 0, false)
	if e != nil {
		t.Fatal(e)
	}
	check("")
	edit := func(target, key string) map[string]any {
		return planner(propose, map[string]any{"kind": "decision", "text": "transfer policy update", "idempotency_key": key, "target_id": target, "expected_revision": 1})
	}
	if edit("missing", "missing")["error"] != "denied" || edit(id, "private")["error"] != "denied" {
		t.Fatal("hidden target distinguishable")
	}
	if e = v.Share(id, 1, "Planner", "transfer rule", 0, false); e != nil {
		t.Fatal(e)
	}
	check("transfer rule")
	if v.SetPaused("Planner", true) != nil || edit(id, "edit")["error"] != "denied" {
		t.Fatal("existing MCP session wrote during pause")
	}
	check("transfer rule")
	if v.SetPaused("Planner", false) != nil {
		t.Fatal("resume")
	}
	pending := edit(id, "edit")
	change, _ := pending["proposal_id"].(string)
	if change == "" || pending["status"] != "pending" {
		t.Fatal("edit failed")
	}
	check("transfer rule")
	updated, e := v.Approve(change, "Planner", "transfer revision", 0, false)
	if e != nil || updated != id {
		t.Fatal("approval changed record identity")
	}
	check("transfer revision")
	if e = v.Delete(id, 2); e != nil {
		t.Fatal(e)
	}
	check("")
	if edit(id, "deleted")["error"] != "denied" {
		t.Fatal("deleted target distinguishable")
	}
	if e = v.Revoke("Planner"); e != nil {
		t.Fatal(e)
	}
	if planner(recall, query)["error"] != "denied" || planner(propose, base)["error"] != "denied" {
		t.Fatal("revoked session remained authorized")
	}
	d.stop()
	if planner(recall, query)["error"] != "unavailable" {
		t.Fatal("offline response must be unavailable")
	}
}

func TestRestoreRequiresKey(t *testing.T) {
	if e := run(t.Context(), []string{"restore", t.TempDir(), "absent.memosatchel.json", "", "--accept-history"}); !errors.Is(e, domain.ErrInvalid) {
		t.Fatal("missing key must reject before opening files")
	}
}

func TestOfflineRehearsal(t *testing.T) {
	dir := t.TempDir() + "/timeline"
	for _, tc := range []struct {
		op string
		ok bool
	}{{"verify", false}, {"rehearse", true}, {"verify", true}, {"rehearse", false}} {
		if (run(t.Context(), []string{tc.op, dir}) == nil) != tc.ok {
			t.Fatalf("unexpected %s result", tc.op)
		}
	}
}
