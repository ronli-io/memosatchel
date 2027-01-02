package main

import (
	"bufio"
	"context"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestTerminalReply(t *testing.T) {
	for _, tc := range []struct {
		name, input, command, want string
		ok                         bool
	}{
		{"banner", "Locked. Type unlock, then home. Type quit to exit.\r\nowner> ", "", "Locked. Type unlock, then home. Type quit to exit.", true},
		{"echo", "unlock\r\nUnlocked\r\nowner> ", "unlock", "Unlocked", true},
		{"no echo", "Locked\nowner> ", "lock", "Locked", true},
		{"multiline", "home\r\nA owner> B\r\nC\r\nowner> ", "home", "A owner> B\nC", true},
		{"partial", "synthetic\nowner>", "lock", "", false},
		{"missing reply", "lock\r\nowner> ", "lock", "", false},
		{"oversized", strings.Repeat("x", 64<<10) + "\nowner> ", "home", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply, ok := terminalReply(bufio.NewReader(strings.NewReader(tc.input)), tc.command)
			if reply != tc.want || ok != tc.ok {
				t.Fatal("incorrect terminal reply classification")
			}
		})
	}
}

// The terminal prompt has no final newline. Consume only one bounded reply,
// tolerating PTY command echo without ever logging the transcript.
func terminalReply(r *bufio.Reader, command string) (string, bool) {
	const prompt = "\nowner> "
	var data strings.Builder
	for data.Len() < 64<<10 {
		b, err := r.ReadByte()
		if err != nil {
			break
		}
		data.WriteByte(b)
		if strings.HasSuffix(data.String(), prompt) {
			reply := strings.ReplaceAll(data.String(), "\r\n", "\n")
			if command != "" {
				reply = strings.TrimPrefix(reply, command+"\n")
			}
			reply, complete := strings.CutSuffix(reply, prompt)
			if !complete {
				break
			}
			return reply, true
		}
	}
	return "", false
}

// Only the isolated Linux harness invokes util-linux script. The deadline
// must remain active until cleanup has sent quit and reaped the child.
func nativeTerminal(t *testing.T, ctx context.Context, dir string) func(string) string {
	t.Helper()
	if _, ok := ctx.Deadline(); !ok {
		t.Fatal("owner terminal requires a deadline")
	}
	cmd := exec.CommandContext(ctx, "script", "-qefc", `exec /tmp/ms-owner owner "$MS_TEST_OWNER_DIR"`, "/dev/null")
	cmd.Env = append(os.Environ(), "MS_TEST_OWNER_DIR="+dir)
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal("owner input failed")
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal("owner output failed")
	}
	if cmd.Start() != nil {
		t.Fatal("owner terminal startup failed")
	}
	t.Cleanup(func() {
		_, err := io.WriteString(in, "quit\n")
		if cmd.Wait() != nil || err != nil {
			t.Error("owner terminal shutdown failed")
		}
	})
	r := bufio.NewReader(out)
	if banner, ok := terminalReply(r, ""); !ok || banner != "Locked. Type unlock, then home. Type quit to exit." {
		t.Fatal("expected locked owner startup")
	}
	return func(line string) string {
		t.Helper()
		if line == "" || line == "quit" || strings.ContainsAny(line, "\r\n") {
			t.Fatal("expected one owner command")
		}
		if _, err := io.WriteString(in, line+"\n"); err != nil {
			t.Fatal("owner command failed")
		}
		reply, ok := terminalReply(r, line)
		if !ok {
			t.Fatal("incomplete owner reply")
		}
		return reply
	}
}
