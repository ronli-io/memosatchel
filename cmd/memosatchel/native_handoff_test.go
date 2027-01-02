package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestNativeHarnessGuard(t *testing.T) {
	for _, tc := range []struct {
		field, value string
		want         bool
	}{
		{"MS_TEST_KEY_STAGE", "create", true},
		{"MS_TEST_KEY_STAGE", "locked", true},
		{"MS_TEST_KEY_STAGE", "reopen", true},
		{"MS_TEST_KEY_STAGE", "independent", true},
		{"MS_TEST_KEY_STAGE", "verify", true},
		{"MS_TEST_KEY_STAGE", "unknown", false},
		{"MS_TEST_ISOLATED", "", false},
		{"MS_TEST_SECRET_SERVICE", "0", false},
		{"HOME", "/home/owner", false},
		{"HOME", "/tmp/../home", false},
		{"XDG_RUNTIME_DIR", "/run/user/1000", false},
		{"DBUS_SESSION_BUS_ADDRESS", "", false},
		{"DBUS_SESSION_BUS_ADDRESS", "tcp:host=localhost", false},
	} {
		env := map[string]string{
			"MS_TEST_ISOLATED": "1", "MS_TEST_SECRET_SERVICE": "1", "MS_TEST_KEY_STAGE": "create",
			"HOME": "/tmp/tmp.sample", "XDG_RUNTIME_DIR": "/tmp/tmp.sample/create-runtime", "DBUS_SESSION_BUS_ADDRESS": "unix:path=/tmp/dbus-example",
		}
		env[tc.field] = tc.value
		if tc.value == "reopen" || tc.value == "independent" || tc.value == "verify" {
			env["XDG_RUNTIME_DIR"] = "/tmp/tmp.sample/" + tc.value + "-runtime"
		}
		if nativeHarness(func(key string) string { return env[key] }) != tc.want {
			t.Errorf("unexpected guard verdict for %s", tc.field)
		}
	}
}

func nativeHarness(get func(string) string) bool {
	home, stage := get("HOME"), get("MS_TEST_KEY_STAGE")
	runtimeDir := "create-runtime"
	switch stage {
	case "create", "locked":
	case "reopen", "independent", "verify":
		runtimeDir = stage + "-runtime"
	default:
		return false
	}
	bus := get("DBUS_SESSION_BUS_ADDRESS")
	return get("MS_TEST_ISOLATED") == "1" && get("MS_TEST_SECRET_SERVICE") == "1" &&
		filepath.Dir(home) == "/tmp" && strings.HasPrefix(home, "/tmp/tmp.") && filepath.Clean(home) == home &&
		get("XDG_RUNTIME_DIR") == filepath.Join(home, runtimeDir) &&
		strings.HasPrefix(bus, "unix:path=/") && !strings.Contains(bus, ";")
}

// Only scripts/linux_keyring_test.sh supplies this disposable home and bus.
// Each phase starts an actual owner terminal. No transcript leaves the test.
func requireNativeHarness(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" || os.Geteuid() != 65534 || !nativeHarness(os.Getenv) {
		t.Skip("requires the isolated Linux keyring harness")
	}
	if _, err := os.Stat("/.dockerenv"); err != nil {
		t.Fatal("expected disposable container")
	}
}

func TestNativeHandoff(t *testing.T) {
	requireNativeHarness(t)
	const exe = "/tmp/ms-owner"
	const approved = "Transfers must be atomic."
	const denied = "Denied or unavailable. Check lock, command and revision."
	stage := os.Getenv("MS_TEST_KEY_STAGE")
	if stage == "independent" || stage == "verify" {
		t.Skip("separate recovery session")
	}
	dir := filepath.Join(os.Getenv("HOME"), "cli")
	// Keep subprocesses alive until their cleanups have run.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	if stage == "create" {
		if exec.CommandContext(ctx, exe, "init", dir).Run() != nil {
			t.Fatal("CLI initialization failed")
		}
		// No controlling terminal in docker run -i. Piped owner input must fail.
		pipe := exec.CommandContext(ctx, exe, "owner", dir)
		pipe.Stdin = strings.NewReader("unlock\nquit\n")
		if err := pipe.Run(); err == nil || pipe.ProcessState == nil || pipe.ProcessState.ExitCode() != 1 {
			t.Fatal("expected refusal without a terminal")
		}
	}
	owner := nativeTerminal(t, ctx, dir)
	expect := func(line, want string) {
		t.Helper()
		if owner(line) != want {
			t.Fatal("unexpected terminal response")
		}
	}
	expect("inbox", denied)
	if stage == "locked" {
		expect("unlock", denied)
		expect("inbox", denied)
		return
	}
	expect("unlock", "Unlocked")
	if stage == "create" {
		expect("connect A Inventory propose 0", "Connected")
		expect("connect B Inventory read 0", "Connected")
	}
	expect("test B", "B Inventory read expires=0")
	reader := nativeClient(t, ctx, exe, dir, "B", "memory_recall")
	if stage == "create" {
		planner := nativeClient(t, ctx, exe, dir, "A", "memory_propose")
		pid := nativeProposal(t, ctx, planner)
		nativeRecall(t, ctx, reader, "transfers", "", "")
		expect("inbox", pid+" from A (untrusted) \"Transfers must be atomic. Pricing stays internal.\"\n")
		if !nativeID.MatchString(owner("approve " + pid + " " + approved)) {
			t.Fatal("expected approved record ID")
		}
	}
	nativeRecall(t, ctx, reader, "transfers", approved, "")
	nativeRecall(t, ctx, reader, "pricing", "", "")
	if stage == "create" {
		nativeBackup(t, owner)
	}
	expect("lock", "Locked")
	nativeRecall(t, ctx, reader, "transfers", "", "locked")
	if stage == "reopen" {
		expect("unlock", "Unlocked")
		nativeRecall(t, ctx, reader, "transfers", approved, "")
		sourceID := nativeRecord(owner("home"))
		t.Run("restore", func(t *testing.T) {
			nativeRestore(t, ctx, exe, os.Getenv("HOME"), sourceID)
		})
		nativeRecall(t, ctx, reader, "transfers", approved, "")
		expect("revoke B", "Revoked")
		nativeRecall(t, ctx, reader, "transfers", "", "denied")
	}
}
