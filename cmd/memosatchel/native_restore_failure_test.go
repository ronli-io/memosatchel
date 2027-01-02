package main

import (
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestRestoreDiagnostic(t *testing.T) {
	for _, tc := range []struct {
		name  string
		parts []string
		ok    bool
	}{
		{"split", []string{"den", "ied\n"}, true},
		{"empty", nil, false},
		{"truncated", []string{"denied"}, false},
		{"extra", []string{"denied\n", "synthetic"}, false},
		{"substitution", []string{"hidden\n", "denied\n"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := restoreDiagnostic{remaining: "denied\n"}
			for _, part := range tc.parts {
				if n, err := d.Write([]byte(part)); n != len(part) || err != nil {
					t.Fatal("diagnostic check interrupted CLI")
				}
			}
			if d.ok() != tc.ok {
				t.Fatal("wrong diagnostic verdict")
			}
		})
	}
}

// Compare output as it arrives without saving or printing subprocess bytes.
type restoreDiagnostic struct {
	remaining  string
	unexpected bool
}

func (d *restoreDiagnostic) Write(p []byte) (int, error) {
	if strings.HasPrefix(d.remaining, string(p)) {
		d.remaining = d.remaining[len(p):]
	} else {
		d.unexpected = true
	}
	return len(p), nil
}

func (d *restoreDiagnostic) ok() bool { return !d.unexpected && d.remaining == "" }

func nativeRestoreFailures(t *testing.T, ctx context.Context, exe, root, backup, identity, wrongIdentity string) {
	t.Helper()
	// Remove the final byte from a separate copy, preserving the original archive.
	in, err := os.Open(backup)
	if err != nil {
		t.Fatal("missing synthetic archive")
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil || info.Size() < 2 {
		t.Fatal("invalid synthetic archive")
	}
	damaged := filepath.Join(root, "truncated.age")
	out, err := os.OpenFile(damaged, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		t.Fatal("cannot prepare truncated archive")
	}
	_, err = io.CopyN(out, in, info.Size()-1)
	if out.Close() != nil || err != nil {
		t.Fatal("cannot truncate synthetic archive")
	}

	const warning = "Backups may restore deleted material. Re-review before sharing. Append --accept-history to proceed.\n"
	const failure = "MemoSatchel unavailable. Check command, permissions and lock state.\n"
	for _, tc := range []struct {
		name, file, key         string
		acknowledge, beforeInit bool
	}{
		{"unacknowledged", backup, identity, false, true},
		{"missing", backup, filepath.Join(root, "missing.agekey"), true, true},
		{"wrong", backup, wrongIdentity, true, false},
		{"damaged", damaged, identity, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(root, tc.name)
			args := []string{"restore", dir, tc.file, tc.key}
			stderr := restoreDiagnostic{remaining: failure}
			if tc.acknowledge {
				args = append(args, "--accept-history")
			} else {
				stderr.remaining = warning + failure
			}
			var stdout restoreDiagnostic
			cmd := exec.CommandContext(ctx, exe, args...)
			cmd.Stdout, cmd.Stderr = &stdout, &stderr
			if err := cmd.Run(); err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || !stdout.ok() || !stderr.ok() {
				t.Fatal("expected sanitized CLI refusal")
			}
			if tc.beforeInit {
				if _, err := os.Lstat(dir); !os.IsNotExist(err) {
					t.Fatal("unexpected destination after early refusal")
				}
				return
			}
			// A failed import may leave an empty vault. No credentials may survive.
			entries, err := os.ReadDir(dir)
			if os.IsNotExist(err) {
				return
			}
			if err != nil {
				t.Fatal("cannot verify failed destination")
			}
			for _, entry := range entries {
				if strings.HasSuffix(entry.Name(), ".token") {
					t.Fatal("adapter credentials after failed restore")
				}
			}
			terminal := nativeTerminal(t, ctx, dir)
			if terminal("unlock") != "Denied or unavailable. Check lock, command and revision." || terminal("home") != "Locked" {
				t.Fatal("failed restore left an accessible vault")
			}
		})
	}
}
