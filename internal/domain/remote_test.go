package domain

import (
	"testing"
	"time"
)

func remoteFixture() (RemotePolicy, AccessClaims, time.Time) {
	now := time.Unix(1700000000, 0)
	p := RemotePolicy{Issuer: "https://auth.example", Resource: "https://vault.example/mcp", Subject: "owner", ClientID: "planner", ConnectionID: "B", Read: true}
	a := AccessClaims{Issuer: p.Issuer, Audience: []string{p.Resource}, Subject: p.Subject, ClientID: p.ClientID, Scope: "memory:recall", IssuedAt: now, Expires: now.Add(5 * time.Minute)}
	return p, a, now
}

// M3-01. These claims are synthetic, at the verification boundary.
func TestRemoteClaims(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*AccessClaims)
	}{
		{"wrong audience", func(a *AccessClaims) { a.Audience = []string{"https://other.example/mcp"} }},
		{"extra audience", func(a *AccessClaims) { a.Audience = append(a.Audience, "https://other.example/mcp") }},
		{"missing audience", func(a *AccessClaims) { a.Audience = nil }},
		{"wrong issuer", func(a *AccessClaims) { a.Issuer += "." }},
		{"wrong client", func(a *AccessClaims) { a.ClientID = "other" }},
		{"other owner", func(a *AccessClaims) { a.Subject = "another" }},
		{"future", func(a *AccessClaims) { a.IssuedAt = a.IssuedAt.Add(time.Second) }},
		{"expired", func(a *AccessClaims) { a.Expires = a.IssuedAt; a.IssuedAt = a.IssuedAt.Add(-time.Minute) }},
		{"too long", func(a *AccessClaims) { a.Expires = a.Expires.Add(time.Nanosecond) }},
		{"no expiry", func(a *AccessClaims) { a.Expires = time.Time{} }},
		{"no issue time", func(a *AccessClaims) { a.IssuedAt = time.Time{} }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, a, now := remoteFixture()
			tt.change(&a)
			if read, write, err := p.Authorize(a, now); err != ErrDenied || read || write {
				t.Fatal("invalid claims must grant nothing")
			}
		})
	}
}

func TestRemoteScope(t *testing.T) {
	for _, tt := range []struct {
		name, scope                          string
		read, propose, wantRead, wantPropose bool
	}{
		{"reader", "memory:recall", true, false, true, false},
		{"planner", "memory:propose", false, true, false, true},
		{"both", "memory:recall memory:propose", true, true, true, true},
		{"reversed", "memory:propose memory:recall", true, true, true, true},
		{"subset", "memory:recall", true, true, true, false},
		{"missing", "", true, true, false, false},
		{"unknown", "memory:recall memory:approve", true, true, false, false},
		{"duplicate", "memory:recall memory:recall", true, true, false, false},
		{"double space", "memory:recall  memory:propose", true, true, false, false},
		{"newline", "memory:recall\nmemory:propose", true, true, false, false},
		{"excess", "memory:recall memory:propose", true, false, false, false},
		{"reader cannot propose", "memory:propose", true, false, false, false},
		{"planner cannot read", "memory:recall", false, true, false, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, a, now := remoteFixture()
			p.Read, p.Propose, a.Scope = tt.read, tt.propose, tt.scope
			if !tt.read {
				p.ConnectionID = "A"
			}
			read, write, err := p.Authorize(a, now)
			var want error
			if !tt.wantRead && !tt.wantPropose {
				want = ErrDenied
			}
			if read != tt.wantRead || write != tt.wantPropose || err != want {
				t.Fatal("scope mismatch")
			}
		})
	}
}

func TestRemotePolicyValidation(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*RemotePolicy)
	}{
		{"empty", func(p *RemotePolicy) { *p = RemotePolicy{} }},
		{"no permissions", func(p *RemotePolicy) { p.Read = false }},
		{"bad connection", func(p *RemotePolicy) { p.ConnectionID = "../A" }},
		{"blank subject", func(p *RemotePolicy) { p.Subject = " " }},
		{"client with control", func(p *RemotePolicy) { p.ClientID = "plan\nner" }},
		{"insecure issuer", func(p *RemotePolicy) { p.Issuer = "http://auth.example" }},
		{"relative resource", func(p *RemotePolicy) { p.Resource = "/mcp" }},
		{"missing host", func(p *RemotePolicy) { p.Resource = "https:///mcp" }},
		{"bad host", func(p *RemotePolicy) { p.Resource = "https://vault..example/mcp" }},
		{"port out of range", func(p *RemotePolicy) { p.Resource = "https://vault.example:65536/mcp" }},
		{"non-root issuer", func(p *RemotePolicy) { p.Issuer += "/tenant" }},
		{"wrong resource path", func(p *RemotePolicy) { p.Resource += "/admin" }},
		{"credentials", func(p *RemotePolicy) { p.Issuer = "https://admin@auth.example" }},
		{"encoded path", func(p *RemotePolicy) { p.Resource = "https://vault.example/%6dcp" }},
		{"query", func(p *RemotePolicy) { p.Issuer += "?" }},
		{"fragment", func(p *RemotePolicy) { p.Resource += "#private" }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			p, a, now := remoteFixture()
			tt.change(&p)
			if p.Validate() != ErrInvalid {
				t.Fatal("invalid policy accepted")
			}
			if read, write, err := p.Authorize(a, now); err == nil || read || write {
				t.Fatal("invalid policy granted access")
			}
		})
	}
}

func TestRemoteAuthority(t *testing.T) {
	for _, tt := range []struct {
		host string
		ok   bool
	}{
		{"vault.example:8443", true},
		{"[::1]:443", true},
		{"127.0.0.1", true},
		{"[vault.example]", false},
		{"vault.example:", false},
		{"vault.example:0", false},
		{"vault.example:invalid", false},
		{"-vault.example", false},
		{"vault.example#", false},
	} {
		t.Run(tt.host, func(t *testing.T) {
			p, _, _ := remoteFixture()
			p.Resource = "https://" + tt.host + "/mcp"
			if (p.Validate() == nil) != tt.ok {
				t.Fatal("unexpected resource validation")
			}
		})
	}
}
