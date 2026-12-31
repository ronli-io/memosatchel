package ledger

import (
	"bytes"
	"fmt"
	"html/template"
	"time"
)

type event struct {
	ID          string `json:"id"`
	UTC         string `json:"utc"`
	Environment string `json:"environment"`
	Action      string `json:"action"`
	Outcome     string `json:"outcome"`
	Target      string `json:"target"`
	Observed    string `json:"observed"`
	Percent     int    `json:"percent"`
	Related     string `json:"related,omitempty"`
}

// Normal promotions require a published start. Emergency rollback requires
// a retained, signed start before changing the simulated state.
func start(publish, retain, run func() error) error {
	if err := publish(); err != nil {
		if retain == nil {
			return err
		}
		if err = retain(); err != nil {
			return err
		}
	}
	return run()
}

func freshness(now, last time.Time) string {
	if last.IsZero() || now.Before(last) {
		return "unknown"
	}
	if now.Sub(last) >= 10*time.Minute {
		return "stale"
	}
	return "current"
}

func (b *bundle) exercise() ([]event, error) {
	epoch := time.Date(2026, 12, 31, 9, 0, 0, 0, time.UTC)
	var events []event
	emit := func(e event) error {
		if err := b.signed(e.ID+".json", e); err != nil {
			return err
		}
		events = append(events, e)
		return nil
	}
	makeEvent := func(minutes int, env, action, outcome, target, obs string, percent int, related string) event {
		return event{fmt.Sprintf("e%02d", len(events)+1), epoch.Add(time.Duration(minutes) * time.Minute).Format(time.RFC3339), env, action, outcome, target, obs, percent, related}
	}
	// The attempted artifact bytes never become event fields. Even a rejected
	// input gets only a fixed reason code and the intended manifest reference.
	attempts := []struct {
		env, action, target, prior, outcome, observed string
		percent                                       int
	}{
		{"production", "deploy", "v1", "unknown", "success", "v1", 100},
		{"staging", "deploy", "v2", "v1", "failed", "v1", 0},
		{"preview", "deploy", "v2", "v1", "cancelled", "v1", 0},
		{"production", "canary", "v2", "v1", "partial", "mixed", 25},
		{"production", "rollback", "v1", "mixed", "success", "v1", 100},
	}
	var canary string
	for i, a := range attempts {
		related := ""
		if a.action == "rollback" {
			related = canary
		}
		begin := makeEvent(i, a.env, a.action, "started", a.target, a.prior, 0, related)
		emergency := a.action == "rollback"
		err := start(func() error {
			// Simulated publication outage.
			if emergency {
				return invalid
			}
			return emit(begin)
		}, func() error {
			if !emergency {
				return invalid
			}
			return b.signed("queue.json", begin)
		}, func() error {
			expected := build(a.target)
			if !approved(b.public, b.load(a.target+".manifest.json"), expected, b.load(a.target+".artifact")) ||
				digest(b.load(a.target+".sbom.json")) != expected.SBOM ||
				digest(b.load(a.target+".provenance.json")) != expected.Provenance {
				return invalid
			}
			if emergency {
				// Reconcile the retained start once the simulated publisher recovers.
				if !valid(b.public, b.load("queue.json"), begin) {
					return invalid
				}
				if err := emit(begin); err != nil {
					return err
				}
				if err := emit(makeEvent(i+1, a.env, "emergency", "reconciled", a.target, a.observed, a.percent, begin.ID)); err != nil {
					return err
				}
			}
			end := makeEvent(i+1, a.env, a.action, a.outcome, a.target, a.observed, a.percent, begin.ID)
			if a.action == "canary" {
				canary = end.ID
			}
			return emit(end)
		})
		if err != nil {
			return nil, err
		}
	}
	for _, reason := range []string{"unsigned", "substituted"} {
		begin := makeEvent(5, "staging", "deploy", "started", "v2", "v1", 0, "")
		if err := emit(begin); err != nil {
			return nil, err
		}
		signed, payload := b.load("v2.manifest.json"), b.load("v2.artifact")
		if reason == "unsigned" {
			signed = nil
		} else {
			payload = []byte("rejected fixture")
		}
		if approved(b.public, signed, build("v2"), payload) {
			return nil, invalid
		}
		if err := emit(makeEvent(5, "staging", reason, "blocked", "v2", "v1", 0, begin.ID)); err != nil {
			return nil, err
		}
	}
	// Independent synthetic inventory can disagree with a successful rollback.
	for _, sample := range []struct {
		minute int
		actual string
	}{{5, "v1"}, {10, "unknown-digest"}, {15, "v1"}} {
		status := "match"
		if sample.actual != "v1" {
			status = "mismatch"
		}
		if err := emit(makeEvent(sample.minute, "production", "observe", status, "v1", sample.actual, 100, "")); err != nil {
			return nil, err
		}
	}
	return events, nil
}

func render(events []event) ([]byte, error) {
	latest := events[len(events)-1]
	at, err := time.Parse(time.RFC3339, latest.UTC)
	if err != nil {
		return nil, invalid
	}
	now := time.Date(2026, 12, 31, 9, 25, 0, 0, time.UTC)
	byEnvironment := make(map[string][]event)
	for _, item := range events {
		byEnvironment[item.Environment] = append(byEnvironment[item.Environment], item)
	}
	var out bytes.Buffer
	err = page.Execute(&out, struct {
		Events        []event
		Latest        event
		Status        string
		Builds        []manifest
		ByEnvironment map[string][]event
	}{events, latest, freshness(now, at), []manifest{build("v1"), build("v2")}, byEnvironment})
	return out.Bytes(), err
}

var page = template.Must(template.New("ledger").Parse(`<!doctype html>
<html lang="en">
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'">
<title>MemoSatchel · Offline rehearsal</title>
<h1>Synthetic deployment rehearsal</h1>
<p>Fixtures only. No service deployed. The bundled public key cannot establish publisher identity.</p>
<h2>Production · vault · {{.Status}}</h2>
<p>Intended {{.Latest.Target}} · Last observed {{.Latest.Observed}} at {{.Latest.UTC}}. Simulation ends at 09:25 UTC.</p>
<h2>Evidence</h2>
<p>Run <code>memosatchel verify DIR</code> before opening. <a href="public.json">Public key</a> · <a href="checkpoint.json">Signed checkpoint</a> · <a href="queue.json">Retained emergency record</a>.</p>
{{range .Builds}}<details><summary>{{.Version}} · SHA-256 {{.Digest}}</summary>
<p>Historical source anchor only. These revisions did not build the fixtures.</p>
<a href="https://github.com/ronli-io/memosatchel/commit/{{.Commit}}" rel="noreferrer">{{.Commit}}</a> ·
<a href="{{.Version}}.manifest.json">Signed manifest</a> · <a href="{{.Version}}.artifact">Fixture</a> ·
<a href="{{.Version}}.sbom.json">Synthetic SBOM</a> · <a href="{{.Version}}.provenance.json">Synthetic provenance</a>
</details>{{end}}
<h2>Browse by environment</h2>
{{range $name, $rows := .ByEnvironment}}<details><summary>{{$name}}</summary>
<ul>{{range $rows}}<li><a href="#{{.ID}}">{{.UTC}} · {{.Action}} · {{.Outcome}}</a></li>{{end}}</ul></details>{{end}}
<h2>Timeline</h2>
<table><thead><tr><th>Record</th><th>UTC</th><th>Environment</th><th>Action</th><th>Outcome</th><th>Target</th><th>Observed</th><th>Progress</th><th>Related</th></tr></thead>
<tbody>{{range .Events}}<tr id="{{.ID}}"><td><a href="{{.ID}}.json">{{.ID}}</a></td><td>{{.UTC}}</td><td>{{.Environment}}</td><td>{{.Action}}</td><td>{{.Outcome}}</td><td><a href="{{.Target}}.manifest.json">{{.Target}}</a></td><td>{{.Observed}}</td><td>{{.Percent}}%</td><td>{{if .Related}}<a href="#{{.Related}}">{{.Related}}</a>{{end}}</td></tr>{{end}}</tbody></table></html>`))
