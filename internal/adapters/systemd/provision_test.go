package systemd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPublishRefusesExistingUnit(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, minerUnit)
	if err := os.WriteFile(path, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := publishUnit(path, filepath.Join(dir, "record"), []byte("new")); !os.IsExist(err) {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "original" {
		t.Fatal("replaced existing unit")
	}
}
