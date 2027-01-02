package main

import (
	"regexp"
	"testing"
)

var nativeHomePath = regexp.MustCompile(`^/tmp/tmp\.[A-Za-z0-9]+$`)

func nativeRecoverySession(get func(string) string) bool {
	home, source := get("HOME"), get("MS_TEST_SOURCE_HOME")
	stage := get("MS_TEST_KEY_STAGE")
	return (stage == "independent" || stage == "verify") && nativeHarness(get) &&
		home != source && nativeHomePath.MatchString(home) && nativeHomePath.MatchString(source) &&
		get("XDG_DATA_HOME") == home+"/data" && get("XDG_CONFIG_HOME") == home+"/config"
}

func TestNativeRecoverySession(t *testing.T) {
	const home, source = "/tmp/tmp.New123", "/tmp/tmp.Original456"
	for _, tc := range []struct {
		name, field, value string
		want               bool
	}{
		{"fresh login", "MS_TEST_KEY_STAGE", "independent", true},
		{"restart", "MS_TEST_KEY_STAGE", "verify", true},
		{"original login", "MS_TEST_KEY_STAGE", "reopen", false},
		{"same home", "MS_TEST_SOURCE_HOME", home, false},
		{"missing source", "MS_TEST_SOURCE_HOME", "", false},
		{"source traversal", "MS_TEST_SOURCE_HOME", source + "/../tmp.New123", false},
		{"non-temporary source", "MS_TEST_SOURCE_HOME", "/home/owner", false},
		{"empty suffix", "HOME", "/tmp/tmp.", false},
		{"unexpected character", "HOME", "/tmp/tmp.New-123", false},
		{"source data", "XDG_DATA_HOME", source + "/data", false},
		{"source config", "XDG_CONFIG_HOME", source + "/config", false},
		{"wrong runtime", "XDG_RUNTIME_DIR", home + "/verify-runtime", false},
		{"no opt-in", "MS_TEST_SECRET_SERVICE", "", false},
		{"no isolation", "MS_TEST_ISOLATED", "0", false},
		{"bus fallback", "DBUS_SESSION_BUS_ADDRESS", "unix:path=/tmp/dbus-example;autolaunch:", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Vary the home or stage with matching XDG paths.
			dir, stage := home, "independent"
			switch tc.field {
			case "HOME":
				dir = tc.value
			case "MS_TEST_KEY_STAGE":
				stage = tc.value
			}
			env := map[string]string{
				"MS_TEST_ISOLATED":         "1",
				"MS_TEST_SECRET_SERVICE":   "1",
				"DBUS_SESSION_BUS_ADDRESS": "unix:path=/tmp/dbus-example",
				"HOME":                     dir,
				"MS_TEST_SOURCE_HOME":      source,
				"MS_TEST_KEY_STAGE":        stage,
				"XDG_RUNTIME_DIR":          dir + "/" + stage + "-runtime",
				"XDG_DATA_HOME":            dir + "/data",
				"XDG_CONFIG_HOME":          dir + "/config",
			}
			env[tc.field] = tc.value
			if nativeRecoverySession(func(key string) string { return env[key] }) != tc.want {
				t.Fatal("unexpected recovery session verdict")
			}
		})
	}
}
