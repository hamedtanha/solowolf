package ownershipstore

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"

	"github.com/hamedtanha/solowolf/internal/service"
)

const maxRecordSize = 4096

var ErrInvalidRecord = errors.New("invalid ownership record")

// ownedByCurrentUser checks the effective UID.
func ownedByCurrentUser(info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Uid == uint32(os.Geteuid())
}

func valid(record service.OwnershipRecord) bool {
	return record.Version == 1 && record.Identity.Valid()
}

// checkDir requires an existing private directory.
// The caller must provide a trusted directory path.
func checkDir(dir string) error {
	info, err := os.Lstat(dir)
	if err != nil {
		return err
	}

	if !info.IsDir() ||
		info.Mode().Perm() != 0700 ||
		!ownedByCurrentUser(info) {
		return ErrInvalidRecord
	}

	return nil
}

func loadRecord(path string) (service.OwnershipRecord, error) {
	var record service.OwnershipRecord

	if err := checkDir(filepath.Dir(path)); err != nil {
		return record, err
	}

	info, err := os.Lstat(path)
	if err != nil {
		return record, err
	}

	if !info.Mode().IsRegular() ||
		info.Mode().Perm() != 0600 ||
		!ownedByCurrentUser(info) ||
		info.Size() > maxRecordSize {
		return record, ErrInvalidRecord
	}

	f, err := os.Open(path)
	if err != nil {
		return record, err
	}
	defer f.Close()

	opened, err := f.Stat()
	if err != nil {
		return record, err
	}

	if !os.SameFile(info, opened) ||
		!opened.Mode().IsRegular() ||
		opened.Mode().Perm() != 0600 ||
		!ownedByCurrentUser(opened) {
		return record, ErrInvalidRecord
	}

	data, err := io.ReadAll(io.LimitReader(f, maxRecordSize+1))
	if err != nil {
		return record, err
	}

	if len(data) > maxRecordSize {
		return record, ErrInvalidRecord
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&record); err != nil {
		return service.OwnershipRecord{}, ErrInvalidRecord
	}

	if err := decoder.Decode(new(any)); err != io.EOF {
		return service.OwnershipRecord{}, ErrInvalidRecord
	}

	if !valid(record) && !emptyRecord(record) {
		return service.OwnershipRecord{}, ErrInvalidRecord
	}

	// Accept only the exact representation written by this store.
	canonical, err := json.Marshal(record)
	if err != nil || !bytes.Equal(data, canonical) {
		return service.OwnershipRecord{}, ErrInvalidRecord
	}

	return record, nil
}

func Save(path string, record service.OwnershipRecord) error {
	if !valid(record) {
		return ErrInvalidRecord
	}

	return createRecord(path, record)
}

func createRecord(path string, record service.OwnershipRecord) error {
	return writeRecord(path, record, os.Link)
}

// writeRecord prepares and syncs a temporary record before publication.
func writeRecord(
	path string,
	record service.OwnershipRecord,
	publish func(string, string) error,
) error {
	dir := filepath.Dir(path)

	if err := checkDir(dir); err != nil {
		return err
	}

	data, err := json.Marshal(record)
	if err != nil {
		return err
	}

	if len(data) > maxRecordSize {
		return ErrInvalidRecord
	}

	f, err := os.CreateTemp(dir, ".ownership-*")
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
