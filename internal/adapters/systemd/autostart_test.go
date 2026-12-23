package systemd

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hamedtanha/solowolf/internal/service"
)

func TestAutostartLink(t *testing.T) {
	unit := filepath.Join(t.TempDir(), minerUnit)
	if err := (AutoState{}).Apply(true, false); err != service.ErrNotConfirmed {
		t.Fatal(err)
	}
	if err := setLink(unit, true); err != nil {
		t.Fatal(err)
	}
	if verifyLink(unit, true) != nil || setLink(unit, true) == nil {
		t.Fatal("unexpected enabled state")
	}
	if err := setLink(unit, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("other", autoLink(unit)); err != nil {
		t.Fatal(err)
	}
	if setLink(unit, true) == nil || setLink(unit, false) == nil {
		t.Fatal("accepted foreign link")
	}
	if dest, err := os.Readlink(autoLink(unit)); err != nil || dest != "other" {
		t.Fatal("foreign link modified")
	}
}

func TestChangeAutoFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	unit := filepath.Join(dir, minerUnit)
	cfg := filepath.Join(dir, "config.json")
	off, on := []byte("off"), []byte("on")
	if err := os.WriteFile(cfg, off, 0600); err != nil {
		t.Fatal(err)
	}
	// Enabling must never create a link if settings publication fails.
	undo, err := changeAutoFiles(dir, unit, cfg, on, off, true)
	if err == nil || verifyLink(unit, false) != nil || undo() != nil {
		t.Fatal("enable modified link before publishing settings")
	}
	undo, err = changeAutoFiles(dir, unit, cfg, off, on, true)
	if err != nil || verifyLink(unit, true) != nil {
		t.Fatal("enable failed", err)
	}
	if err := undo(); err != nil || verifyLink(unit, false) != nil {
		t.Fatal("enable rollback failed", err)
	}
	if raw, err := os.ReadFile(cfg); err != nil || string(raw) != "off" {
		t.Fatal("settings not restored")
	}
	if _, err := changeAutoFiles(dir, unit, cfg, off, on, true); err != nil {
		t.Fatal(err)
	}
	undo, err = changeAutoFiles(dir, unit, cfg, on, off, false)
	if err != nil || verifyLink(unit, false) != nil {
		t.Fatal("disable failed", err)
	}
	if err := undo(); err != nil || verifyLink(unit, true) != nil {
		t.Fatal("disable rollback failed", err)
	}
	// If settings unexpectedly drift while disabling, leave the link absent.
	if err := os.WriteFile(cfg, []byte("drift"), 0600); err != nil {
		t.Fatal(err)
	}
	undo, err = changeAutoFiles(dir, unit, cfg, on, off, false)
	if err == nil || verifyLink(unit, false) != nil {
		t.Fatal("disable did not remove the link first")
	}
	if undo() == nil || verifyLink(unit, false) != nil {
		t.Fatal("restored autostart with unverified settings")
	}
}
