package ownershipstore

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/hamedtanha/solowolf/internal/service"
)

func TestVerifiedInitialization(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")
	id := fixture().Identity

	evidence, err := ReadEvidence(path)
	if !errors.Is(err, os.ErrNotExist) ||
		evidence.Resolve(id) != service.OwnershipUnknown {
		t.Fatal("missing storage must remain unknown")
	}

	if err := Initialize(path); err != nil {
		t.Fatal(err)
	}

	evidence, err = ReadEvidence(path)
	if err != nil ||
		evidence.Resolve(id) != service.Unmanaged {
		t.Fatal("expected verified empty storage")
	}

	if err := Initialize(path); !errors.Is(err, os.ErrExist) {
		t.Fatal("initialization must not replace storage")
	}

	if err := Save(path, fixture()); !errors.Is(err, os.ErrExist) {
		t.Fatal("ordinary save must not replace empty record")
	}

	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}

	evidence, err = ReadEvidence(path)
	if !errors.Is(err, os.ErrNotExist) ||
		evidence.Resolve(id) != service.OwnershipUnknown {
		t.Fatal("deleted record must remain unknown")
	}
}

func TestManagedEvidence(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")
	record := fixture()

	if err := Save(path, record); err != nil {
		t.Fatal(err)
	}

	evidence, err := ReadEvidence(path)
	if err != nil ||
		evidence.Resolve(record.Identity) != service.Managed {
		t.Fatal("expected matching managed evidence")
	}

	if err := Initialize(path); !errors.Is(err, os.ErrExist) {
		t.Fatal("managed record must not be reinitialized")
	}
}

func TestCorruptedEvidence(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")

	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}

	evidence, err := ReadEvidence(path)
	if err == nil ||
		evidence.Resolve(fixture().Identity) != service.OwnershipUnknown {
		t.Fatal("corrupted storage must remain unknown")
	}
}

func TestIncompleteEvidence(t *testing.T) {
	tests := map[string]string{
		"missing identity":   `{"version":1}`,
		"null identity":      `{"version":1,"identity":null}`,
		"empty object":       `{"version":1,"identity":{}}`,
		"partial identity":   `{"version":1,"identity":{"unit_id":""}}`,
		"duplicate version":  `{"version":1,"version":1,"identity":{"unit_id":"","fragment_path":"","config_digest":""}}`,
		"duplicate identity": `{"version":1,"identity":{},"identity":{"unit_id":"","fragment_path":"","config_digest":""}}`,
	}

	for name, raw := range tests {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(privateTempDir(t), "ownership.json")

			if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
				t.Fatal(err)
			}

			evidence, err := ReadEvidence(path)
			if !errors.Is(err, ErrInvalidRecord) {
				t.Fatalf("expected invalid record, got %v", err)
			}

			if evidence.Status != service.RecordUnknown {
				t.Fatalf("unexpected status: %v", evidence.Status)
			}
		})
	}
}
