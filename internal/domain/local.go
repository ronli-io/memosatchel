package domain

import "regexp"

var (
	localName = regexp.MustCompile(`^[A-Z][A-Za-z0-9_]{0,31}$`)
	factKey   = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)
)

// ValidName limits space and connection names to safe path and SQL identifier components.
func ValidName(s string) bool { return localName.MatchString(s) }

// ValidKey accepts an unset key or a short, portable fact identifier.
func ValidKey(s string) bool { return s == "" || factKey.MatchString(s) }

// Screening limits obvious mistakes. Never rely on it to classify arbitrary secrets.
var credential = regexp.MustCompile(`(?i)(-----BEGIN [A-Z ]*PRIVATE KEY-----|AGE-SECRET-KEY-1|Bearer\s+\S+|(?:password|passwd|api[_-]?key|access[_-]?token|secret)\s*[:=]\s*\S+|(?:gh[pousr]_|sk-)[a-zA-Z0-9_-]{16,})`)

func Sensitive(s string) bool { return credential.MatchString(s) }

// Only literal formatting choices qualify. Model-supplied kind alone carries no trust.
func CapturePreferences() [4]string {
	return [4]string{"Use metric units.", "Use imperial units.", "Use dark mode.", "Use light mode."}
}

func (p Proposal) LowRiskPreference() bool {
	if p.Kind != "preference" || p.TargetID != "" {
		return false
	}
	for _, text := range CapturePreferences() {
		if p.Text == text {
			return true
		}
	}
	return false
}
