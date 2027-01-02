package owner

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/ronli-io/memosatchel/internal/app"
	"github.com/ronli-io/memosatchel/internal/domain"
)

const exportSuffix = ".memosatchel.json"

var errBackupFull = errors.New("backup storage limit reached")

func backupFailure(err error) error {
	if errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT) {
		return errBackupFull
	}
	return err
}

func exclusive(path, suffix string, write func(io.Writer) error) error {
	if !filepath.IsAbs(path) || !strings.HasSuffix(path, suffix) {
		return domain.ErrInvalid
	}
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	e = write(f)
	if e == nil {
		e = f.Sync()
	}
	e = errors.Join(e, f.Close())
	if e != nil {
		return errors.Join(e, os.Remove(path))
	}
	return nil
}

func (c *console) save(args []string) (string, error) {
	if len(args) != 3 {
		return "", domain.ErrInvalid
	}
	if args[0] == "export" {
		if args[1] != "PLAINTEXT" {
			return "", domain.ErrInvalid
		}
		data, e := c.vault.Export()
		if e != nil {
			return "", e
		}
		defer clear(data)
		return "Plaintext exported", exclusive(args[2], exportSuffix, func(out io.Writer) error { _, err := out.Write(data); return err })
	}
	a, e := os.Stat(filepath.Dir(args[1]))
	if e != nil {
		return "", e
	}
	b, e := os.Stat(filepath.Dir(args[2]))
	if e != nil {
		return "", e
	}
	if os.SameFile(a, b) {
		return "", domain.ErrInvalid
	}
	// The identity finishes first. A later archive sync or close failure
	// can leave it behind, so recovery guidance calls for two new paths.
	return "Encrypted backup saved. Store the recovery key separately.", exclusive(args[1], ".age", func(out io.Writer) error {
		return exclusive(args[2], ".agekey", func(key io.Writer) error { return c.vault.Backup(out, key) })
	})
}

// ImportPlaintext never opens a pre-existing vault. The destination gets its own
// OS key store item and no adapter credentials, including the demo credentials.
func ImportPlaintext(dir, path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()

	if !strings.HasSuffix(path, exportSuffix) {
		return domain.ErrInvalid
	}
	data, e := io.ReadAll(io.LimitReader(f, app.MaxSnapshot+1))
	if e != nil {
		return e
	}
	defer clear(data)
	return initialize(dir, func(v *app.Vault) error { return v.Import(data) })
}

func Recover(dir, path, identity string) error {
	if identity == "" {
		return domain.ErrInvalid
	}
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	info, e := os.Lstat(identity)
	if e != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 || info.Size() > 256 {
		return domain.ErrInvalid
	}
	key, e := os.ReadFile(identity)
	if e != nil {
		return e
	}
	defer clear(key)
	return initialize(dir, func(v *app.Vault) error { return v.Restore(f, key) })
}
