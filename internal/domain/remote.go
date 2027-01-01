package domain

import (
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// RemotePolicy binds an owner-selected OAuth principal to one local connection.
// Claims cannot choose the connection or add operations to this ceiling.
type RemotePolicy struct {
	Issuer, Resource, Subject, ClientID, ConnectionID string
	Read, Propose                                     bool
}

// AccessClaims must come from a verified access token.
type AccessClaims struct {
	Issuer, Subject, ClientID, Scope string
	Audience                         []string
	IssuedAt, Expires                time.Time
}

var dnsLabel = regexp.MustCompile(`^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`)

// Require literal HTTPS origins and a fixed path. Never normalize an identifier
// from a request into a match for the configured issuer or audience.
func remoteURL(raw, path string) bool {
	u, err := url.Parse(raw)
	if err != nil || raw != "https://"+u.Host+path {
		return false
	}
	host := u.Hostname()
	if host == "" || strings.HasSuffix(u.Host, ":") {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return false
		}
	}
	if strings.HasPrefix(u.Host, "[") {
		ip, err := netip.ParseAddr(host)
		return err == nil && ip.Is6() && ip.Zone() == ""
	}
	if len(host) > 253 {
		return false
	}
	for _, part := range strings.Split(host, ".") {
		if !dnsLabel.MatchString(part) {
			return false
		}
	}
	return true
}

func (p RemotePolicy) Validate() error {
	if !remoteURL(p.Issuer, "") || !remoteURL(p.Resource, "/mcp") || !ValidName(p.ConnectionID) || (!p.Read && !p.Propose) {
		return ErrInvalid
	}
	for _, s := range []string{p.Subject, p.ClientID} {
		if !validText(s, 256) || strings.TrimSpace(s) != s || strings.IndexFunc(s, unicode.IsControl) >= 0 {
			return ErrInvalid
		}
	}
	return nil
}

// Authorize checks the complete requested scope set. The vault must still
// enforce current connection rights and record grants for every operation.
func (p RemotePolicy) Authorize(a AccessClaims, now time.Time) (read, propose bool, err error) {
	if err := p.Validate(); err != nil {
		return false, false, err
	}
	if a.Issuer != p.Issuer || a.ClientID != p.ClientID || a.Subject != p.Subject ||
		len(a.Audience) != 1 || a.Audience[0] != p.Resource ||
		now.IsZero() || a.IssuedAt.IsZero() || a.Expires.IsZero() ||
		now.Before(a.IssuedAt) || !now.Before(a.Expires) || a.Expires.Sub(a.IssuedAt) > 5*time.Minute {
		return false, false, ErrDenied
	}
	switch a.Scope {
	case "memory:recall":
		read = true
	case "memory:propose":
		propose = true
	case "memory:recall memory:propose", "memory:propose memory:recall":
		read, propose = true, true
	default:
		return false, false, ErrDenied
	}
	if read && !p.Read || propose && !p.Propose {
		return false, false, ErrDenied
	}
	return read, propose, nil
}

// RemoteScopes returns the requested discovery ceiling only if the entire
// request fits the live connection. The issuer can grant a narrower subset.
func RemoteScopes(read, propose, canRead, canPropose bool) ([]string, error) {
	if !read && !propose {
		return nil, ErrInvalid
	}
	if read && !canRead || propose && !canPropose {
		return nil, ErrDenied
	}
	var scopes []string
	if read {
		scopes = append(scopes, "memory:recall")
	}
	if propose {
		scopes = append(scopes, "memory:propose")
	}
	return scopes, nil
}
