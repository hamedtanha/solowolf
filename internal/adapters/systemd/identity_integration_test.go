package systemd

import (
	"os"
	"runtime"
	"testing"
)

func TestLiveIdentity(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux required")
	}

	unit := os.Getenv("SOLOWOLF_TEST_UNIT")
	if unit == "" {
		t.Skip("SOLOWOLF_TEST_UNIT not specified")
	}

	before, err := Inspect(unit)
	if err != nil {
		t.Fatal(err)
	}

	first, err := before.Identity()
	if err != nil {
		t.Fatal(err)
	}

	after, err := Inspect(unit)
	if err != nil {
		t.Fatal(err)
	}

	second, err := after.Identity()
	if err != nil {
		t.Fatal(err)
	}

	if first != second {
		t.Fatal("service identity changed")
	}

	if before != after {
		t.Fatal("service snapshot changed")
	}

	t.Logf("Unit: %s", first.UnitID)
	t.Logf("Drop-ins: %s", before.DropInPaths)
	t.Logf("NeedDaemonReload: %s", before.NeedDaemonReload)
	t.Logf("Fingerprint: %s", first.ConfigDigest)
	t.Log("Identity and snapshot remained unchanged")
}
