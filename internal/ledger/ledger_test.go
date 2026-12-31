package ledger

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRehearse(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "exercise")
	if err := Rehearse(dir); err != nil {
		t.Fatal(err)
	}
	if err := Rehearse(dir); err == nil {
		t.Fatal("existing ledger overwritten")
	}
	if err := Verify(dir); err != nil {
		t.Fatal(err)
	}
	page, err := os.ReadFile(filepath.Join(dir, "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Synthetic", "staging", "failed", "cancelled", "partial", "rollback", "mismatch", "mixed", "stale", "emergency", "blocked", "manifest", "SBOM", "provenance", "checkpoint", "default-src 'none'"} {
		if !bytes.Contains(page, []byte(want)) {
			t.Errorf("missing %s", want)
		}
	}
	for _, bad := range []string{"<script", " src=", "PRIVATE KEY", "private-marker"} {
		if bytes.Contains(page, []byte(bad)) {
			t.Fatal("unsafe output")
		}
	}
	for _, name := range []string{"index.html", "v2.artifact", "v1.manifest.json", "v2.sbom.json", "v2.provenance.json", "e01.json", "queue.json", "checkpoint.json", "public.json"} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(dir, name)
			original, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			altered := append([]byte("private-marker"), original...)
			if err = os.WriteFile(path, altered, 0600); err != nil {
				t.Fatal(err)
			}
			if err = Verify(dir); err == nil || strings.Contains(err.Error(), "private-marker") {
				t.Fatal("unsafe tamper handling")
			}
			if err = os.WriteFile(path, original, 0600); err != nil {
				t.Fatal(err)
			}
		})
	}
	if err = Verify(dir); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "unexpected"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if Verify(dir) == nil {
		t.Fatal("unexpected file accepted")
	}
}

func TestPromotion(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	trusted := build("v2")
	for _, tc := range []struct {
		name   string
		mutate func(*manifest)
	}{
		{"repo", func(m *manifest) { m.Repository = "other" }},
		{"workflow", func(m *manifest) { m.Workflow = "other" }},
		{"ref", func(m *manifest) { m.Ref = "other" }},
		{"commit", func(m *manifest) { m.Commit = "abc" }},
		{"artifact", func(m *manifest) { m.Digest = "private-marker" }},
		{"inventory", func(m *manifest) { m.SBOM = "private-marker" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := trusted
			tc.mutate(&bad)
			if approved(pub, seal(priv, bad), trusted, artifact("v2")) {
				t.Fatal("unauthorized manifest")
			}
		})
	}
	if approved(pub, nil, trusted, artifact("v2")) || approved(pub, seal(priv, trusted), trusted, []byte("substituted")) {
		t.Fatal("unsigned or substituted artifact")
	}
	if !approved(pub, seal(priv, trusted), trusted, artifact("v2")) {
		t.Fatal("blocked valid fixture")
	}
}

func TestStrictSignedSchema(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	m := build("v1")
	for _, addition := range []string{`"unknown":"private-marker",`, `"ref":"private-marker",`, `"Ref":"private-marker",`} {
		dirty := append([]byte("{"+addition), encode(m)[1:]...)
		if valid(pub, encode(envelope{dirty, ed25519.Sign(priv, dirty)}), m) {
			t.Fatal("extra field accepted")
		}
	}
}

func TestBlockBeforeRollout(t *testing.T) {
	failure := errors.New("publication unavailable")
	ran := false
	err := start(func() error { return failure }, nil, func() error { ran = true; return nil })
	if err == nil || ran {
		t.Fatal("started despite publication failure")
	}
	err = start(func() error { return failure }, func() error { return failure }, func() error { ran = true; return nil })
	if err == nil || ran {
		t.Fatal("started despite missing emergency evidence")
	}
}

func TestFreshness(t *testing.T) {
	now := time.Unix(2000, 0)
	for _, tc := range []struct {
		age  time.Duration
		want string
	}{
		{-time.Second, "unknown"}, {0, "current"}, {9 * time.Minute, "current"}, {10 * time.Minute, "stale"},
	} {
		if freshness(now, now.Add(-tc.age)) != tc.want {
			t.Fatal("wrong freshness")
		}
	}
}

func TestChronologicalEvidence(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "exercise")
	if err := Rehearse(dir); err != nil {
		t.Fatal(err)
	}
	entries, err := filepath.Glob(filepath.Join(dir, "e??.json"))
	if err != nil || len(entries) != 18 {
		t.Fatal("incomplete timeline")
	}
	var previous, canary string
	for _, path := range entries {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var e envelope
		var item event
		if json.Unmarshal(data, &e) != nil || json.Unmarshal(e.Payload, &item) != nil {
			t.Fatal("invalid record")
		}
		if item.UTC < previous {
			t.Errorf("nonchronological event %s", item.ID)
		}
		previous = item.UTC
		if item.Outcome == "partial" {
			canary = item.ID
		}
		if item.Action == "rollback" && item.Outcome == "started" {
			queued, err := os.ReadFile(filepath.Join(dir, "queue.json"))
			if err != nil || !bytes.Equal(data, queued) || canary == "" || item.Related != canary {
				t.Fatal("missing rollback evidence")
			}
		}
	}
}

func TestExactFilenames(t *testing.T) {
	dir := t.TempDir() + "/ledger"
	if Rehearse(dir) != nil || os.Rename(dir+"/e01.json", dir+"/E01.json") != nil {
		t.Fatal("fixture")
	}
	if Verify(dir) == nil {
		t.Error("noncanonical event filename")
	}
}
