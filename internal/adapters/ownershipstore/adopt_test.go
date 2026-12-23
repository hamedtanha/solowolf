package ownershipstore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/service"
)

func adoptionFixture(t *testing.T) (
	string,
	service.Identity,
	service.AdoptionPlan,
) {
	t.Helper()

	path := filepath.Join(privateTempDir(t), "ownership.json")
	id := fixture().Identity

	if err := Initialize(path); err != nil {
		t.Fatal(err)
	}

	evidence, err := ReadEvidence(path)
	if err != nil {
		t.Fatal(err)
	}

	plan, err := service.PlanAdoption(id, evidence)
	if err != nil {
		t.Fatal(err)
	}

	return path, id, plan
}

func TestCommitAdoption(t *testing.T) {
	path, id, plan := adoptionFixture(t)

	observe := func(unit string) (service.Identity, error) {
		if unit != id.UnitID {
			t.Fatalf("unexpected unit: %s", unit)
		}
		return id, nil
	}

	if err := CommitAdoption(path, plan, true, observe); err != nil {
		t.Fatal(err)
	}

	evidence, err := ReadEvidence(path)
	if err != nil {
		t.Fatal(err)
	}

	if evidence.Resolve(id) != service.Managed {
		t.Fatal("ownership was not persisted")
	}

	err = CommitAdoption(path, plan, true, observe)
	if !errors.Is(err, service.ErrAlreadyManaged) {
		t.Fatalf("unexpected repeat adoption: %v", err)
	}
}

func TestRejectedAdoptionPreservesRecord(t *testing.T) {
	path, id, plan := adoptionFixture(t)

	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	changed := id
	changed.ConfigDigest = strings.Repeat("b", 64)
	if changed.ConfigDigest == id.ConfigDigest {
		changed.ConfigDigest = strings.Repeat("c", 64)
	}

	observationError := errors.New("inspection unavailable")

	tests := []struct {
		name      string
		confirmed bool
		observe   func(string) (service.Identity, error)
		want      error
	}{
		{
			"cancelled",
			false,
			nil,
			service.ErrConsentRequired,
		},
		{
			"missing reader",
			true,
			nil,
			ErrObservationRequired,
		},
		{
			"identity drift",
			true,
			func(string) (service.Identity, error) {
				return changed, nil
			},
			service.ErrAdoptionDrift,
		},
		{
			"inspection failed",
			true,
			func(string) (service.Identity, error) {
				return service.Identity{}, observationError
			},
			observationError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := CommitAdoption(
				path, plan, tt.confirmed, tt.observe,
			)

			if !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}

			after, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}

			if string(before) != string(after) {
				t.Fatal("record changed after rejection")
			}
		})
	}
}

func TestConcurrentAdoption(t *testing.T) {
	path, id, plan := adoptionFixture(t)

	observe := func(string) (service.Identity, error) {
		return id, nil
	}

	const workers = 8

	start := make(chan struct{})
	results := make(chan error, workers)

	for i := 0; i < workers; i++ {
		go func() {
			<-start
			results <- CommitAdoption(path, plan, true, observe)
		}()
	}

	close(start)

	success := 0
	rejected := 0

	for i := 0; i < workers; i++ {
		err := <-results

		switch {
		case err == nil:
			success++
		case errors.Is(err, service.ErrAlreadyManaged):
			rejected++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if success != 1 || rejected != workers-1 {
		t.Fatalf("success=%d rejected=%d", success, rejected)
	}

	saved, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if saved.Resolve(id) != service.Managed {
		t.Fatal("incorrect final ownership")
	}
}
