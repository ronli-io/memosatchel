package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNativeRecoveryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "fixture")
	if err := os.WriteFile(path, []byte("synthetic"), 0600); err != nil {
		t.Fatal("fixture creation failed")
	}
	if err := os.Symlink(path, path+".link"); err != nil {
		t.Fatal("fixture link failed")
	}
	for _, tc := range []struct {
		path string
		ok   bool
	}{
		{path, true}, {path + ".link", false}, {dir, false}, {path + ".missing", false},
	} {
		if nativeRecoveryFile(tc.path) != tc.ok {
			t.Error("incorrect recovery file verdict")
		}
	}
	if os.Chmod(path, 0644) != nil || nativeRecoveryFile(path) {
		t.Error("expected private file")
	}
	if os.Chmod(path, 0600) != nil || os.Truncate(path, 0) != nil || nativeRecoveryFile(path) {
		t.Error("expected populated file")
	}
}

// Check metadata only. Never open the recovery identity in the test driver.
func nativeRecoveryFile(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.Mode().IsRegular() && info.Mode().Perm() == 0600 && info.Size() > 0
}

func nativeBackup(t *testing.T, root string, owner func(string) string) {
	t.Helper()
	for _, folder := range []string{"copies", "keys"} {
		if os.MkdirAll(filepath.Join(root, folder), 0700) != nil {
			t.Fatal("cannot create isolated backup folders")
		}
	}
	// Produce a second legitimate identity so the unrelated-key case exercises
	// an actual mismatched pair, not a parser error.
	for _, name := range []string{"inventory", "other"} {
		backup := filepath.Join(root, "copies", name+".age")
		key := filepath.Join(root, "keys", name+".agekey")
		if owner("backup "+backup+" "+key) != "Encrypted backup saved. Store the recovery key separately." || !nativeRecoveryFile(backup) || !nativeRecoveryFile(key) {
			t.Fatal("expected two private backup outputs")
		}
	}
}

func nativeRestore(t *testing.T, ctx context.Context, exe, root, oldID string) {
	t.Helper()
	if oldID == "" {
		t.Fatal("missing source record")
	}
	backup := filepath.Join(root, "copies", "inventory.age")
	key := filepath.Join(root, "keys", "inventory.agekey")
	nativeRestoreFailures(t, ctx, exe, root, backup, key, filepath.Join(root, "keys", "other.agekey"))
	dir := filepath.Join(root, "restored")
	cmd := exec.CommandContext(ctx, exe, "restore", dir, backup, key, "--accept-history")
	var output nativeDiagnostics
	cmd.Stdout, cmd.Stderr = &output, &output
	if cmd.Run() != nil || output.seen.Load() {
		t.Fatal("expected silent CLI restore")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal("missing restored vault")
	}
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".token") {
			t.Fatal("restored credential")
		}
	}
	owner := nativeTerminal(t, ctx, dir)
	if owner("home") != "Locked" || owner("unlock") != "Unlocked" {
		t.Fatal("unexpected restored lock state")
	}
	home := owner("home")
	id := nativeRecord(home)
	if id == "" || id == oldID || strings.Contains(home, "Connection ") || !nativeHistory(owner("inspect "+id), id) {
		t.Fatal("expected private history with a fresh identifier and no connections")
	}
	// Reuse the exact original name to catch grants that survive by name.
	if owner("connect B Inventory read 0") != "Connected" {
		t.Fatal("fresh reader failed")
	}
	reader := nativeClient(t, ctx, exe, dir, "B", "memory_recall")
	nativeRecall(t, ctx, reader, "transfers", "", "")
	nativeRecall(t, ctx, reader, "pricing", "", "")
	const wording = "Transfers require review."
	if owner("grant "+id+" 1 B 0 false - "+wording) != "Granted" {
		t.Fatal("fresh grant failed")
	}
	nativeRecall(t, ctx, reader, "transfers", wording, "")
	nativeRecall(t, ctx, reader, "pricing", "", "")
}
