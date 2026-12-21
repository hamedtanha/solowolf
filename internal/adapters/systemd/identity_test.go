package systemd

import (
	"path/filepath"
	"testing"

	"github.com/hamedtanha/solowolf/internal/service"
)

func TestObservedIdentity(t *testing.T) {
	dir := t.TempDir()
	fragment := filepath.Join(dir, "miner.service")
	dropIn := filepath.Join(dir, "10-cpu.conf")

	writeConfig(t, fragment, "[Service]\n")
	writeConfig(t, dropIn, "CPUQuota=95%\n")

	s := Snapshot{
		ID:               "miner.service",
		LoadState:        "loaded",
		FragmentPath:     fragment,
		DropInPaths:      dropIn,
		NeedDaemonReload: "no",
	}

	id, err := s.Identity()
	if err != nil || !id.Valid() {
		t.Fatalf("invalid identity: %v", err)
	}

	record := service.OwnershipRecord{
		Version:  1,
		Identity: id,
	}

	writeConfig(t, dropIn, "CPUQuota=50%\n")

	changed, err := s.Identity()
	if err != nil {
		t.Fatal(err)
	}

	if record.Resolve(changed) != service.OwnershipUnknown {
		t.Fatal("configuration change not detected")
	}

	for _, state := range []string{"yes", "", "unknown"} {
		s.NeedDaemonReload = state

		if _, err := s.Identity(); err == nil {
			t.Fatal("unconfirmed configuration accepted")
		}
	}

	s.NeedDaemonReload = "no"
	s.LoadState = "not-found"

	if _, err := s.Identity(); err == nil {
		t.Fatal("unloaded unit accepted")
	}
}
