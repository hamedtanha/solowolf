package systemd

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/hamedtanha/solowolf/internal/service"
)

func TestGuardedReplace(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "unit")
	old, next := []byte("old"), []byte("next")
	if err := os.WriteFile(path, old, 0600); err != nil {
		t.Fatal(err)
	}
	if done, err := replaceExpected(dir, path, next, old); done || !errors.Is(err, service.ErrPlanChanged) {
		t.Fatal("ignored drift")
	}
	if done, err := replaceExpected(dir, path, old, next); !done || err != nil {
		t.Fatal(err)
	}
	if done, err := replaceExpected(dir, path, next, old); !done || err != nil {
		t.Fatal(err)
	}
	if raw, err := os.ReadFile(path); err != nil || string(raw) != "old" {
		t.Fatal("restore failed")
	}
}
