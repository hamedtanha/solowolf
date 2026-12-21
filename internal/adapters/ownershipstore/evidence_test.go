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
