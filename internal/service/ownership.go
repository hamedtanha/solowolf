package service

type RecordStatus uint8

const (
	RecordUnknown RecordStatus = iota
	RecordEmpty
	RecordPresent
)

type OwnershipEvidence struct {
	Status RecordStatus
	Record OwnershipRecord
}

// Resolve determines ownership from verified evidence.
// Missing or invalid evidence never grants management rights.
func (e OwnershipEvidence) Resolve(observed Identity) Ownership {
	if !observed.Valid() {
		return OwnershipUnknown
	}

	switch e.Status {
	case RecordEmpty:
		if e.Record != (OwnershipRecord{}) {
			return OwnershipUnknown
		}
		return Unmanaged

	case RecordPresent:
		return e.Record.Resolve(observed)

	default:
		return OwnershipUnknown
	}
}
