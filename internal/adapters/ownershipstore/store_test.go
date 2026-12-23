package ownershipstore

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/service"
)

func fixture() service.OwnershipRecord {
	return service.OwnershipRecord{
		Version: 1,
		Identity: service.Identity{
			UnitID:       "cpuminer.service",
			FragmentPath: "/etc/systemd/system/cpuminer.service",
			ConfigDigest: strings.Repeat("a", 64),
		},
	}
}

func TestRoundTrip(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")
	want := fixture()

	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}

	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Fatal("record changed after persistence")
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}

	if info.Mode().Perm() != 0600 {
		t.Fatal("unsafe record permissions")
	}
}

func TestMissingRecord(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")

	record, err := Load(path)
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("unexpected error: %v", err)
	}

	if record.Resolve(fixture().Identity) != service.OwnershipUnknown {
		t.Fatal("missing record granted ownership")
	}
}

func TestInvalidRecords(t *testing.T) {
	tests := []string{
		"",
		"{",
		"{}",
		`{"version":99}`,
		`{"version":1,"unexpected":true}`,
		strings.Repeat("x", maxRecordSize+1),
	}

	for _, data := range tests {
		path := filepath.Join(privateTempDir(t), "ownership.json")

		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}

		record, err := Load(path)
		if err == nil {
			t.Fatal("invalid record accepted")
		}

		if record.Resolve(fixture().Identity) != service.OwnershipUnknown {
			t.Fatal("invalid record granted ownership")
		}
	}
}

func TestUnsafePermissions(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")

	if err := Save(path, fixture()); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(path); err == nil {
		t.Fatal("unsafe permissions accepted")
	}
}

func TestSymlinkRejected(t *testing.T) {
	dir := privateTempDir(t)
	target := filepath.Join(dir, "record.json")
	link := filepath.Join(dir, "ownership.json")

	if err := Save(target, fixture()); err != nil {
		t.Fatal(err)
	}

	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(link); err == nil {
		t.Fatal("symlink accepted")
	}
}

func TestInvalidSavePreservesRecord(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")
	want := fixture()

	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}

	if err := Save(path, service.OwnershipRecord{}); err == nil {
		t.Fatal("invalid save accepted")
	}

	got, err := Load(path)
	if err != nil || got != want {
		t.Fatal("existing record was damaged")
	}
}

func privateTempDir(t *testing.T) string {
	t.Helper()

	dir := t.TempDir()

	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}

	return dir
}

func TestExistingRecordCannotBeOverwritten(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")
	original := fixture()

	if err := Save(path, original); err != nil {
		t.Fatal(err)
	}

	changed := original
	changed.Identity.ConfigDigest = strings.Repeat("b", 64)

	if err := Save(path, changed); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing record rejection: %v", err)
	}

	got, err := Load(path)
	if err != nil || got != original {
		t.Fatal("original ownership record changed")
	}
}

func TestConcurrentCreation(t *testing.T) {
	path := filepath.Join(privateTempDir(t), "ownership.json")
	results := make(chan error, 8)

	for i := 0; i < 8; i++ {
		go func() {
			results <- Save(path, fixture())
		}()
	}

	success := 0

	for i := 0; i < 8; i++ {
		err := <-results

		switch {
		case err == nil:
			success++
		case errors.Is(err, os.ErrExist):
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}

	if success != 1 {
		t.Fatalf("expected one successful writer, got %d", success)
	}

	got, err := Load(path)
	if err != nil || got != fixture() {
		t.Fatal("invalid persisted record")
	}
}
