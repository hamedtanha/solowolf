package ownershipstore

import "github.com/hamedtanha/solowolf/internal/service"

func emptyRecord(record service.OwnershipRecord) bool {
	return record.Version == 1 &&
		record.Identity == (service.Identity{})
}

// Initialize creates an explicit empty record.
// It never replaces existing storage.
func Initialize(path string) error {
	return createRecord(path, service.OwnershipRecord{
		Version: 1,
	})
}

// Load preserves the existing managed-record API.
func Load(path string) (service.OwnershipRecord, error) {
	record, err := loadRecord(path)
	if err != nil {
		return service.OwnershipRecord{}, err
	}

	if !valid(record) {
		return service.OwnershipRecord{}, ErrInvalidRecord
	}

	return record, nil
}

// ReadEvidence distinguishes explicit empty storage
// from missing or invalid records.
func ReadEvidence(path string) (service.OwnershipEvidence, error) {
	record, err := loadRecord(path)
	if err != nil {
		return service.OwnershipEvidence{}, err
	}

	if emptyRecord(record) {
		return service.OwnershipEvidence{
			Status: service.RecordEmpty,
		}, nil
	}

	return service.OwnershipEvidence{
		Status: service.RecordPresent,
		Record: record,
	}, nil
}
