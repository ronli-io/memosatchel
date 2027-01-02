package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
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

const (
	backupFolder    = "/mnt/ms-backup/copies"
	identityFolder  = "/mnt/ms-identity/keys"
	restoredWording = "Transfers require review."
)

func nativeBackup(t *testing.T, owner func(string) string) {
	t.Helper()
	for _, folder := range []string{backupFolder, identityFolder} {
		if os.Mkdir(folder, 0700) != nil {
			t.Fatal("cannot create isolated backup folders")
		}
	}
	// Produce a second legitimate identity so the unrelated-key case exercises
	// an actual mismatched pair, not a parser error.
	for _, name := range []string{"inventory", "other"} {
		backup := filepath.Join(backupFolder, name+".age")
		key := filepath.Join(identityFolder, name+".agekey")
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
	backup := filepath.Join(backupFolder, "inventory.age")
	key := filepath.Join(identityFolder, "inventory.agekey")
	nativeRestoreFailures(t, ctx, exe, root, backup, key, filepath.Join(identityFolder, "other.agekey"))
	if nativeRestorePair(t, ctx, exe, root) == oldID {
		t.Fatal("restore reused the original record ID")
	}
}

func nativeRestorePair(t *testing.T, ctx context.Context, exe, root string) string {
	t.Helper()
	backup := filepath.Join(backupFolder, "inventory.age")
	key := filepath.Join(identityFolder, "inventory.agekey")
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
	if id == "" || strings.Contains(home, "Connection ") || !nativeHistory(owner("inspect "+id), id) {
		t.Fatal("expected private history with a fresh identifier and no connections")
	}
	// Reuse the exact original name to catch grants that survive by name.
	if owner("connect B Inventory read 0") != "Connected" {
		t.Fatal("fresh reader failed")
	}
	reader := nativeClient(t, ctx, exe, dir, "B", "memory_recall")
	nativeRecall(t, ctx, reader, "transfers", "", "")
	nativeRecall(t, ctx, reader, "pricing", "", "")
	if owner("grant "+id+" 1 B 0 false - "+restoredWording) != "Granted" {
		t.Fatal("fresh grant failed")
	}
	nativeRecall(t, ctx, reader, "transfers", restoredWording, "")
	nativeRecall(t, ctx, reader, "pricing", "", "")
	return id
}

// Run on a new bus and login collection, with no source key in that collection.
// The original vault stays intact and must refuse unlock with the new keyring.
func TestIndependentRecovery(t *testing.T) {
	requireNativeHarness(t)
	if !nativeRecoverySession(os.Getenv) {
		t.Skip("requires a separate recovery home")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	t.Cleanup(cancel)
	const exe = "/tmp/ms-owner"
	home := os.Getenv("HOME")
	if os.Getenv("MS_TEST_KEY_STAGE") == "independent" {
		sourceDir := filepath.Join(os.Getenv("MS_TEST_SOURCE_HOME"), "cli")
		if !nativeRecoveryFile(filepath.Join(sourceDir, "vault.id")) {
			t.Fatal("missing source fixture")
		}
		source := nativeTerminal(t, ctx, sourceDir)
		if source("unlock") != "Denied or unavailable. Check lock, command and revision." || source("home") != "Locked" {
			t.Fatal("new session unexpectedly opened the original vault")
		}
		nativeRestorePair(t, ctx, exe, home)
		// Restrict only the disposable directories we created. Docker discards
		// both tmpfs mounts when the isolated test container exits.
		for _, folder := range []string{backupFolder, identityFolder} {
			if os.Chmod(folder, 0) != nil {
				t.Fatal("cannot isolate recovery inputs")
			}
		}
		return
	}
	// After another daemon restart, neither original recovery path is available.
	for _, path := range []string{backupFolder + "/inventory.age", identityFolder + "/inventory.agekey"} {
		if _, err := os.Lstat(path); !os.IsPermission(err) {
			t.Fatal("expected recovery inputs to be inaccessible")
		}
	}
	dir := filepath.Join(home, "restored")
	owner := nativeTerminal(t, ctx, dir)
	if owner("home") != "Locked" || owner("unlock") != "Unlocked" {
		t.Fatal("could not reopen restored vault")
	}
	reader := nativeClient(t, ctx, exe, dir, "B", "memory_recall")
	nativeRecall(t, ctx, reader, "transfers", restoredWording, "")
	nativeRecall(t, ctx, reader, "pricing", "", "")
}
