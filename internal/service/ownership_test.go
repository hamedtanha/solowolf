package service

import (
	"strings"
	"testing"
)

func TestOwnershipResolution(t *testing.T) {
	id := Identity{
		UnitID:       "miner.service",
		FragmentPath: "/etc/systemd/system/miner.service",
		ConfigDigest: strings.Repeat("a", 64),
	}

	record := OwnershipRecord{
		Version:  1,
		Identity: id,
	}

	changed := id
	changed.ConfigDigest = strings.Repeat("b", 64)

	invalid := record
	invalid.Version = 99

	tests := []struct {
		name     string
		evidence OwnershipEvidence
		observed Identity
		want     Ownership
	}{
		{
			"unknown storage",
			OwnershipEvidence{},
			id,
			OwnershipUnknown,
		},
		{
			"verified empty",
			OwnershipEvidence{Status: RecordEmpty},
			id,
			Unmanaged,
		},
		{
			"matching record",
			OwnershipEvidence{RecordPresent, record},
			id,
			Managed,
		},
		{
			"changed configuration",
			OwnershipEvidence{RecordPresent, record},
			changed,
			OwnershipUnknown,
		},
		{
			"invalid record",
			OwnershipEvidence{RecordPresent, invalid},
			id,
			OwnershipUnknown,
		},
		{
			"invalid observed identity",
			OwnershipEvidence{Status: RecordEmpty},
			Identity{},
			OwnershipUnknown,
		},
		{
			"contradictory evidence",
			OwnershipEvidence{RecordEmpty, record},
			id,
			OwnershipUnknown,
		},
		{
			"missing record",
			OwnershipEvidence{Status: RecordPresent},
			id,
			OwnershipUnknown,
		},
		{
			"invalid status",
			OwnershipEvidence{Status: RecordStatus(255)},
			id,
			OwnershipUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.evidence.Resolve(tt.observed)

			if got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
