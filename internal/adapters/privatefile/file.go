// Package privatefile handles small private files under trusted parent paths.
package privatefile

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

var ErrUnsafe = errors.New("unsafe private file or directory")

// ownedByCurrentUser checks the effective UID.
func ownedByCurrentUser(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Geteuid())
}

// CheckDir requires an existing private directory.
// The caller must provide a trusted directory path.
func CheckDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}

	if !info.IsDir() ||
		info.Mode().Perm() != 0700 ||
		!ownedByCurrentUser(info) {
		return ErrUnsafe
	}

	return nil
}

func Read(path string, limit int) ([]byte, error) {
	if err := CheckDir(filepath.Dir(path)); err != nil {
		return nil, err
	}

	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Mode().Perm() != 0600 ||
		!ownedByCurrentUser(info) ||
		info.Size() > int64(limit) {
		return nil, ErrUnsafe
	}

	// Reject a substituted symlink and avoid blocking on a substituted FIFO.
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}

	if !os.SameFile(info, opened) ||
		!opened.Mode().IsRegular() ||
		opened.Mode().Perm() != 0600 ||
		!ownedByCurrentUser(opened) ||
		opened.Size() > int64(limit) {
		return nil, ErrUnsafe
	}

	data, err := io.ReadAll(io.LimitReader(f, int64(limit)+1))
	if err != nil {
		return nil, err
	}

	if len(data) > limit {
		return nil, ErrUnsafe
	}

	return data, nil
}

func Write(path string, data []byte, publish func(string, string) error) error {
	dir := filepath.Dir(path)

	if err := CheckDir(dir); err != nil {
		return err
	}

	f, err := os.CreateTemp(dir, ".private-*")
	if err != nil {
		return err
	}

	defer os.Remove(f.Name())
	defer f.Close()

	if err := f.Chmod(0600); err != nil {
		return err
	}

	if _, err := f.Write(data); err != nil {
		return err
	}

	if err := f.Sync(); err != nil {
		return err
	}

	if err := f.Close(); err != nil {
		return err
	}

	if err := publish(f.Name(), path); err != nil {
		return err
	}

	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()

	return d.Sync()
}
