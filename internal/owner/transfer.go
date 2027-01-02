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

var (
	errBackupFull       = errors.New("backup storage limit reached")
	errTransferFinalize = errors.New("transfer output could not be finalized")
	errBackupFinalize   = errors.New("backup could not be finalized")
)

func backupFailure(err error) error {
	if errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT) {
		return errBackupFull
	}
	if errors.Is(err, errTransferFinalize) {
		return errBackupFinalize
	}
	return err
}

type transferFile interface {
	io.Writer
	Stat() (os.FileInfo, error)
	Sync() error
	Close() error
}

type transferCreator func(string) (transferFile, error)

func createTransferFile(path string) (transferFile, error) {
	return os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
}

func checkOutput(path string, created os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil || !os.SameFile(created, current) {
		return errors.Join(errTransferFinalize, err)
	}
	return nil
}

func (create transferCreator) exclusive(path, suffix string, write func(io.Writer) error) (os.FileInfo, error) {
	if !filepath.IsAbs(path) || !strings.HasSuffix(path, suffix) {
		return nil, domain.ErrInvalid
	}
	f, err := create(path)
	if err != nil {
		return nil, err
	}
	created, err := f.Stat()
	if err != nil {
		// Without the original file identity we cannot safely clean up by name.
		return nil, errors.Join(errTransferFinalize, err, f.Close())
	}
	writeErr := write(f)
	var syncErr error
	if writeErr == nil {
		syncErr = f.Sync()
	}
	closeErr := f.Close()
	// Never follow a replacement symlink. This check and removal are not
	// atomic, so transfer directories must remain private and trusted.
	if err := checkOutput(path, created); err != nil {
		return nil, errors.Join(err, writeErr, syncErr, closeErr)
	}
	if syncErr != nil || closeErr != nil {
		return nil, errors.Join(errTransferFinalize, writeErr, syncErr, closeErr, os.Remove(path))
	}
	if writeErr != nil {
		return nil, errors.Join(writeErr, os.Remove(path))
	}
	return created, nil
}

func (c *console) save(args []string) (string, error) {
	return c.saveWith(args, createTransferFile)
}

func (c *console) saveWith(args []string, create transferCreator) (string, error) {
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
		_, e = create.exclusive(args[2], exportSuffix, func(out io.Writer) error {
			_, err := out.Write(data)
			return err
		})
		if e != nil {
			return "", e
		}
		return "Plaintext exported", nil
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
	var identity os.FileInfo
	_, e = create.exclusive(args[1], ".age", func(out io.Writer) error {
		var err error
		identity, err = create.exclusive(args[2], ".agekey", func(key io.Writer) error { return c.vault.Backup(out, key) })
		return err
	})
	if e != nil {
		return "", e
	}
	// The identity may have moved while the archive was syncing.
	if err := checkOutput(args[2], identity); err != nil {
		return "", err
	}
	return "Encrypted backup saved. Store the recovery key separately.", nil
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
