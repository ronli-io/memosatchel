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

// Only the isolated keyring harness runs this, before creating the recovery pair.
func TestBackupCapacity(t *testing.T) {
	requireNativeHarness(t)
	if os.Getenv("MS_TEST_KEY_STAGE") != "create" {
		t.Skip("requires the initial disposable session")
	}
	const exe = "/tmp/ms-owner"
	const message = "Backup failed. Check free space and storage limits for the vault, backup and recovery key. Keep previous backups and retry with new paths."
	for _, tc := range []struct{ name, mount string }{
		{"archive", "/mnt/ms-backup"},
		{"identity", "/mnt/ms-identity"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			t.Cleanup(cancel)
			dir := filepath.Join(os.Getenv("HOME"), "capacity-"+tc.name)
			if exec.CommandContext(ctx, exe, "init", dir).Run() != nil {
				t.Fatal("fixture init failed")
			}
			owner := nativeTerminal(t, ctx, dir)
			if owner("unlock") != "Unlocked" || !nativeID.MatchString(owner("add Inventory decision - 0 synthetic capacity check")) {
				t.Fatal("cannot prepare backup fixture")
			}
			release := fillRecoveryMount(t, tc.mount)
			privateDir := func(root string) string {
				t.Helper()
				path, err := os.MkdirTemp(root, "capacity-")
				if err != nil {
					t.Fatal("cannot create isolated output directory")
				}
				t.Cleanup(func() {
					if os.RemoveAll(path) != nil {
						t.Error("capacity fixture cleanup failed")
					}
				})
				return path
			}
			archives := privateDir("/mnt/ms-backup")
			identities := privateDir("/mnt/ms-identity")
			save := func(name string) string {
				return owner("backup " + filepath.Join(archives, name+".age") + " " + filepath.Join(identities, name+".agekey"))
			}
			if save("failed") != message {
				t.Fatal("expected sanitized capacity hint")
			}
			for _, folder := range []string{archives, identities} {
				if entries, err := os.ReadDir(folder); err != nil || len(entries) != 0 {
					t.Fatal("partial output after write failure")
				}
			}
			release()
			if save("retry") != "Encrypted backup saved. Store the recovery key separately." {
				t.Fatal("backup retry failed")
			}
			restored := dir + "-restored"
			if exec.CommandContext(ctx, exe, "restore", restored, filepath.Join(archives, "retry.age"), filepath.Join(identities, "retry.agekey"), "--accept-history").Run() != nil {
				t.Fatal("retry restore failed")
			}
			check := nativeTerminal(t, ctx, restored)
			if check("unlock") != "Unlocked" {
				t.Fatal("cannot unlock restored fixture")
			}
			id := nativeRecord(check("home"))
			if id == "" || !strings.Contains(check("inspect "+id), `"synthetic capacity check"`) {
				t.Fatal("restored fixture missing")
			}
		})
	}
}
