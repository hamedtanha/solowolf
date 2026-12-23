package systemd

import (
	"os"
	"path/filepath"
	"syscall"
	"time"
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

func TestVerifyInstalledUnit(t *testing.T) {
	root := t.TempDir()
	unit := filepath.Join(root, "systemd", "user", minerUnit)
	if err := os.MkdirAll(filepath.Dir(unit), 0700); err != nil {
		t.Fatal(err)
	}
	want := []byte("expected unit")
	if err := os.WriteFile(unit, want, 0600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyInstalledUnit(root, want, false); err != nil {
		t.Fatal(err)
	}
	if VerifyInstalledUnit(root, want, true) == nil || VerifyInstalledUnit(root, []byte("other"), false) == nil {
		t.Fatal("accepted interrupted autostart or settings drift")
	}
	if err := setLink(unit, true); err != nil {
		t.Fatal(err)
	}
	if VerifyInstalledUnit(root, want, false) == nil || VerifyInstalledUnit(root, want, true) != nil {
		t.Fatal("incorrect enabled verification")
	}
	if err := setLink(unit, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(unit); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(root, "other")
	if err := os.WriteFile(other, want, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(other, unit); err != nil {
		t.Fatal(err)
	}
	if VerifyInstalledUnit(root, want, false) == nil {
		t.Fatal("accepted symlink")
	}
	if err := os.Remove(unit); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(unit, 0600); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { result <- VerifyInstalledUnit(root, want, false) }()
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("accepted FIFO")
		}
	case <-time.After(time.Second):
		t.Fatal("blocked on FIFO")
	}
}
