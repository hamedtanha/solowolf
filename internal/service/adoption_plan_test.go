package service

import (
	"errors"
	"strings"
	"testing"
)

func TestAdoptionPlan(t *testing.T) {
	id := Identity{
		UnitID:       "cpuminer.service",
		FragmentPath: "/etc/systemd/system/cpuminer.service",
		ConfigDigest: strings.Repeat("a", 64),
	}

	empty := OwnershipEvidence{Status: RecordEmpty}

	managed := OwnershipEvidence{
		Status: RecordPresent,
		Record: OwnershipRecord{
			Version:  1,
			Identity: id,
		},
	}

	unknown := OwnershipEvidence{}

	plan, err := PlanAdoption(id, empty)
	if err != nil || plan.Identity() != id {
		t.Fatalf("preview failed: %v", err)
	}

	if _, err := PlanAdoption(id, managed); !errors.Is(err, ErrAlreadyManaged) {
		t.Fatalf("managed preview: %v", err)
	}

	if _, err := PlanAdoption(id, unknown); !errors.Is(err, ErrOwnershipUnknown) {
		t.Fatalf("unknown preview: %v", err)
	}

	changed := id
	changed.ConfigDigest = strings.Repeat("b", 64)

	renamed := id
	renamed.UnitID = "other.service"

	moved := id
	moved.FragmentPath = "/opt/other.service"

	tests := []struct {
		name      string
		plan      AdoptionPlan
		observed  Identity
		evidence  OwnershipEvidence
		confirmed bool
		want      error
	}{
		{"confirmed", plan, id, empty, true, nil},
		{"cancelled", plan, id, empty, false, ErrConsentRequired},
		{"config drift", plan, changed, empty, true, ErrAdoptionDrift},
		{"unit drift", plan, renamed, empty, true, ErrAdoptionDrift},
		{"path drift", plan, moved, empty, true, ErrAdoptionDrift},
		{"storage lost", plan, id, unknown, true, ErrOwnershipUnknown},
		{"already adopted", plan, id, managed, true, ErrAlreadyManaged},
		{"zero plan", AdoptionPlan{}, id, empty, true, ErrOwnershipUnknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record, err := tt.plan.Confirm(
				tt.observed,
				tt.evidence,
				tt.confirmed,
			)

			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}

			if err != nil {
				if record != (OwnershipRecord{}) {
					t.Fatal("record produced on failure")
				}
				return
			}

			if record.Resolve(id) != Managed {
				t.Fatal("invalid proposed ownership record")
			}
		})
	}
}
