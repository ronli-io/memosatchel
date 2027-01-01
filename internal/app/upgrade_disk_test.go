package app

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

// Logical byte lengths sampled together. The sampled peak can miss short
// spikes and does not measure filesystem allocation or physical free space.
type upgradeDisk struct {
	Before, Peak, After, JournalPeak, Samples int64
	Elapsed                                   time.Duration
}

func (d *upgradeDisk) sample(db string) (int64, error) {
	for _, suffix := range []string{"-wal", "-shm"} {
		if _, err := os.Lstat(db + suffix); err == nil {
			return 0, errors.New("unexpected WAL sidecar")
		} else if !errors.Is(err, os.ErrNotExist) {
			return 0, err
		}
	}
	info, err := os.Lstat(db)
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, errors.New("invalid database file")
	}
	total := info.Size()
	journal, err := os.Lstat(db + "-journal")
	if err == nil {
		if !journal.Mode().IsRegular() {
			return 0, errors.New("invalid rollback journal")
		}
		total += journal.Size()
		d.JournalPeak = max(d.JournalPeak, journal.Size())
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	d.Peak = max(d.Peak, total)
	d.Samples++
	return total, nil
}

func measureUpgradeDisk(dir string, unlock func() error) (d upgradeDisk, err error) {
	db := filepath.Join(dir, "vault.db")
	d.Before, err = d.sample(db)
	if err != nil {
		return
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	ticker := time.NewTicker(time.Millisecond)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				done <- nil
				return
			case <-ticker.C:
				if _, e := d.sample(db); e != nil {
					done <- e
					return
				}
			}
		}
	}()
	defer func() {
		close(stop)
		sampleErr := <-done
		var finalErr error
		d.After, finalErr = d.sample(db)
		err = errors.Join(err, sampleErr, finalErr)
	}()
	start := time.Now()
	err = unlock()
	d.Elapsed = time.Since(start)
	return
}

func TestUpgradeDiskSamples(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "vault.db")
	journal := db + "-journal"
	if err := os.WriteFile(db, make([]byte, 100), 0600); err != nil {
		t.Fatal(err)
	}
	// Advancing virtual time exercises the concurrent sampler without relying
	// on filesystem speed or scheduler timing. Maxima occur at different ticks.
	synctest.Test(t, func(t *testing.T) {
		d, err := measureUpgradeDisk(dir, func() error {
			for _, tc := range []struct{ db, journal int }{{110, 80}, {150, 12}} {
				if err := os.WriteFile(db, make([]byte, tc.db), 0600); err != nil {
					return err
				}
				if err := os.WriteFile(journal, make([]byte, tc.journal), 0600); err != nil {
					return err
				}
				time.Sleep(1500 * time.Microsecond)
				synctest.Wait()
			}
			return os.Remove(journal)
		})
		if err != nil || d.Before != 100 || d.Peak != 190 || d.After != 150 || d.JournalPeak != 80 || d.Elapsed != 3*time.Millisecond || d.Samples < 4 {
			t.Fatalf("sample=%+v err=%v", d, err)
		}
	})
}

func TestMeasureUpgradeDisk(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "vault.db")
	if _, err := measureUpgradeDisk(dir, func() error { t.Fatal("unlocked without database"); return nil }); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("missing database was ignored")
	}
	if err := os.WriteFile(db, make([]byte, 10), 0600); err != nil {
		t.Fatal(err)
	}
	d, err := measureUpgradeDisk(dir, func() error { return os.Truncate(db, 25) })
	if err != nil || d.Before != 10 || d.After != 25 || d.Peak != 25 || d.Samples < 2 {
		t.Fatal("missing endpoint measurements")
	}
	failure := errors.New("unlock failed")
	if _, err := measureUpgradeDisk(dir, func() error { return failure }); !errors.Is(err, failure) {
		t.Fatal("unlock failure was lost")
	}
	for _, suffix := range []string{"-wal", "-shm", "-journal"} {
		if err := os.Mkdir(db+suffix, 0700); err != nil {
			t.Fatal(err)
		}
		if _, err := measureUpgradeDisk(dir, func() error { return nil }); err == nil {
			t.Fatal("unexpected sidecar ignored")
		}
		if err := os.Remove(db + suffix); err != nil {
			t.Fatal(err)
		}
	}
}
