package domain

import (
	"strings"
	"testing"
)

func TestLocalIdentifiers(t *testing.T) {
	for _, tc := range []struct {
		value     string
		name, key bool
	}{
		{"", false, true},
		{"A", true, true},
		{"Planner_2", true, true},
		{"1Project", false, true},
		{"project", false, true},
		{"liquid-cost", false, true},
		{"Plan/ner", false, false},
		{"../A", false, false},
		{"Planner;DROP", false, false},
		{"Nø", false, false},
		{"Name\n", false, false},
		{strings.Repeat("X", 32), true, true},
		{strings.Repeat("X", 33), false, true},
		{strings.Repeat("X", 64), false, true},
		{strings.Repeat("X", 65), false, false},
	} {
		if ValidName(tc.value) != tc.name || ValidKey(tc.value) != tc.key {
			t.Errorf("unexpected identifier result for %q", tc.value)
		}
	}
}
