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
