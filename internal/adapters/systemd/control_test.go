package systemd

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/ownershipstore"
	"github.com/hamedtanha/solowolf/internal/service"
)

func TestControlRefusal(t *testing.T) {
	c := UserControl{ReadOnly: true}
	if err := c.Apply(service.ControlPlan{}, false); !errors.Is(err, service.ErrNotConfirmed) {
		t.Fatal(err)
	}
	if err := c.Apply(service.ControlPlan{}, true); !errors.Is(err, service.ErrReadOnly) {
		t.Fatal(err)
	}
}

func TestUserControlLab(t *testing.T) {
	if os.Getenv("SOLOWOLF_CONTROL_LAB") != "1" {
		t.Skip("requires an explicit user session lab run")
	}
	root := os.Getenv("XDG_RUNTIME_DIR")
	if runtime.GOOS != "linux" || os.Geteuid() == 0 || !filepath.IsAbs(root) {
		t.Fatal("use a regular Linux login")
	}
	dir := filepath.Join(root, "systemd", "user")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	file, err := os.CreateTemp(dir, "solowolf-lab-*.service")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file.Name())
	unit := filepath.Base(file.Name())
	_, err = file.WriteString("[Service]\nExecStart=/usr/bin/sleep 120\nRuntimeMaxSec=125\n")
	if closeErr := file.Close(); err != nil || closeErr != nil {
		t.Fatal(err, closeErr)
	}
	s, err := inspectUnit(unit, "--user")
	if err != nil || s.FragmentPath != file.Name() || s.DropInPaths != "" || s.Runtime() != service.Stopped {
		t.Fatalf("unexpected lab unit: %v %+v", err, s)
	}
	id, err := s.Identity()
	if err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	if err := os.Chmod(state, 0700); err != nil {
		t.Fatal(err)
	}
	rev := "one"
	c := UserControl{RecordPath: filepath.Join(state, "owner.json"), Revision: func() (string, error) { return rev, nil }}
	if err := ownershipstore.Save(c.RecordPath, service.OwnershipRecord{Version: 1, Identity: id}); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := exec.Command("systemctl", "--user", "stop", "--", unit).Run(); err != nil {
			t.Error(err)
		}
	}()
	for _, action := range []service.Action{service.Start, service.Restart, service.Stop} {
		o, err := c.observe(unit)
		if err != nil {
			t.Fatal(err)
		}
		p, err := service.PlanControl(o, action)
		if err != nil {
			t.Fatal(err)
		}
		rev = "two"
		if err := c.apply(unit, p, true); !errors.Is(err, service.ErrPlanChanged) {
			t.Fatalf("expected revision drift, got %v", err)
		}
		rev = "one"
		if err := c.apply(unit, p, true); err != nil {
			t.Fatalf("%s: %v", action, err)
		}
		t.Logf("%s verified for %s", action, unit)
	}
}
