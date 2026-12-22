package ownershipstore

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/hamedtanha/solowolf/internal/adapters/privatefile"
	"github.com/hamedtanha/solowolf/internal/service"
)

const maxRecordSize = 4096

var ErrInvalidRecord = errors.New("invalid ownership record")

func valid(record service.OwnershipRecord) bool {
	return record.Version == 1 && record.Identity.Valid()
}

func storageError(err error) error {
	if errors.Is(err, privatefile.ErrUnsafe) {
		return ErrInvalidRecord
	}
	return err
}

func checkDir(dir string) error {
	return storageError(privatefile.CheckDir(dir))
}

func loadRecord(path string) (service.OwnershipRecord, error) {
	var record service.OwnershipRecord
	data, err := privatefile.Read(path, maxRecordSize)
	if err != nil {
		return record, storageError(err)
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
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}

	if len(data) > maxRecordSize {
		return ErrInvalidRecord
	}

	return storageError(privatefile.Write(path, data, publish))
}
