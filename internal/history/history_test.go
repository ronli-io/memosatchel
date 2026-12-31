package history

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

// M1-06. The latest failed attempt must never replace the observed version.
func TestSnapshot(t *testing.T) {
	last := time.Date(2026, 12, 30, 9, 20, 0, 0, time.UTC)
	for _, tt := range []struct {
		age   time.Duration
		state string
	}{
		{-time.Second, "unknown"},
		{9 * time.Minute, "fresh"},
		{10 * time.Minute, "stale"},
		{time.Hour, "stale"},
	} {
		t.Run(tt.state, func(t *testing.T) {
			var out bytes.Buffer
			if err := Generate(&out, last.Add(tt.age)); err != nil {
				t.Fatal(err)
			}
			html := out.String()
			for _, want := range []string{"Synthetic", "success", "rollback", "partial", "failed", "cancelled", `href="#e2"`, "Last observed v1", "Intended v3", "Status " + tt.state, "default-src 'none'"} {
				if !strings.Contains(html, want) {
					t.Errorf("missing %q", want)
				}
			}
			for _, bad := range []string{"http:", "https:", "src=", "<script"} {
				if strings.Contains(html, bad) {
					t.Error("external or active content in snapshot")
				}
			}
		})
	}
}

func TestRejectBeforeRendering(t *testing.T) {
	for _, tt := range []struct {
		name, from, to string
	}{
		{"unknown field", "target,", "target,secret,"},
		{"duplicate field", "observed", "target"},
		{"wrong case", "id,", "ID,"},
		{"extra value", "e1,", "e1,private-marker,"},
		{"injected content", "success", "private-marker"},
		{"non UTC", "00Z", "00+04:00"},
		{"invalid version", "v1", "private-marker"},
		{"duplicate id", "e2,", "e1,"},
		{"unknown rollback", "e2,v1", "e9,v1"},
		{"malformed last event", "failed", "private-marker"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			bad := strings.Replace(fixture, tt.from, tt.to, 1)
			if bad == fixture {
				t.Fatal("mutation missed fixture")
			}
			var out bytes.Buffer
			err := render(&out, time.Now(), bad)
			if err == nil || out.Len() != 0 || strings.Contains(err.Error(), "private-marker") {
				t.Fatal("unsafe event handling")
			}
		})
	}
}
