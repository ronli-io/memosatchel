// Package history renders the offline, synthetic M1 deployment timeline.
package history

import (
	"encoding/csv"
	"errors"
	"html/template"
	"io"
	"regexp"
	"slices"
	"strings"
	"time"
)

// Each row combines an attempt's outcome with a simultaneous observation.
// A failed attempt can still have a different intended and observed version.
const fixture = `id,utc,action,outcome,target,rollback_of,observed
e1,2026-12-30T09:00:00Z,deploy,success,v1,,v1
e2,2026-12-30T09:05:00Z,deploy,partial,v2,,mixed
e3,2026-12-30T09:10:00Z,rollback,success,v1,e2,v1
e4,2026-12-30T09:15:00Z,deploy,cancelled,v3,,v1
e5,2026-12-30T09:20:00Z,deploy,failed,v3,,v1
`

type event struct {
	ID, UTC, Action, Outcome, Target, RollbackOf, Observed string
}

var (
	invalid   = errors.New("invalid deployment fixture")
	idPattern = regexp.MustCompile(`^e[1-9][0-9]{0,5}$`)
	version   = regexp.MustCompile(`^v[1-9][0-9]{0,5}$`)
)

func (e event) valid(previous map[string]event) bool {
	if !idPattern.MatchString(e.ID) || previous[e.ID].ID != "" || !version.MatchString(e.Target) ||
		(e.Observed != "mixed" && !version.MatchString(e.Observed)) {
		return false
	}
	switch e.Outcome {
	case "success", "partial", "failed", "cancelled":
	default:
		return false
	}
	switch e.Action {
	case "deploy":
		return e.RollbackOf == ""
	case "rollback":
		return previous[e.RollbackOf].Action == "deploy"
	default:
		return false
	}
}

// Generate evaluates observation age once, when the static file is generated.
func Generate(out io.Writer, now time.Time) error {
	return render(out, now, fixture)
}

func render(out io.Writer, now time.Time, data string) error {
	// Exact header and fixed row width reject additional or renamed fields.
	rows, err := csv.NewReader(strings.NewReader(data)).ReadAll()
	if err != nil || len(rows) < 2 || !slices.Equal(rows[0], []string{"id", "utc", "action", "outcome", "target", "rollback_of", "observed"}) {
		return invalid
	}
	var events []event
	previous := make(map[string]event)
	var last time.Time
	for _, row := range rows[1:] {
		e := event{row[0], row[1], row[2], row[3], row[4], row[5], row[6]}
		stamp, err := time.Parse(time.RFC3339, e.UTC)
		if err != nil || stamp.UTC().Format(time.RFC3339) != e.UTC || !stamp.After(last) || !e.valid(previous) {
			return invalid
		}
		last = stamp
		previous[e.ID] = e
		events = append(events, e)
	}
	status := "fresh"
	if now.Before(last) {
		status = "unknown"
	} else if now.Sub(last) >= 10*time.Minute {
		status = "stale"
	}
	return page.Execute(out, struct {
		Events            []event
		Latest            event
		Status, Generated string
	}{events, events[len(events)-1], status, now.UTC().Format(time.RFC3339)})
}

var page = template.Must(template.New("timeline").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="default-src 'none'">
<title>MemoSatchel · Synthetic deployment history</title>
</head>
<body>
<h1>Synthetic deployment history</h1>
<p>MemoSatchel · Staging fixture only. No official deployments.</p>
<p><strong>Status {{.Status}}</strong> at generation time {{.Generated}}.
Regenerate this offline snapshot to update observation age.</p>
<p>Last observed {{.Latest.Observed}} at {{.Latest.UTC}} · Intended {{.Latest.Target}}</p>
<table>
<caption>Simulated attempts and observations</caption>
<thead><tr><th>Event</th><th>Time (UTC)</th><th>Action</th><th>Outcome</th><th>Target</th><th>Observed</th></tr></thead>
<tbody>{{range .Events}}
<tr id="{{.ID}}"><th><a href="#{{.ID}}">{{.ID}}</a></th><td>{{.UTC}}</td>
<td>{{.Action}}{{if .RollbackOf}} of <a href="#{{.RollbackOf}}">{{.RollbackOf}}</a>{{end}}</td>
<td>{{.Outcome}}</td><td>{{.Target}}</td><td>{{.Observed}}</td></tr>{{end}}
</tbody>
</table>
</body>
</html>
`))
