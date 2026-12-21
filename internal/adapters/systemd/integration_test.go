package systemd

import (
	"os"
	"runtime"
	"testing"
)

func TestInspectLinuxService(t *testing.T) {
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

	after, err := Inspect(unit)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Before: %+v", before)
	t.Logf("After:  %+v", after)

	if before.LoadState != "loaded" {
		t.Fatal("expected loaded service")
	}

	if before != after {
		t.Fatal("service snapshot changed between inspections")
	}
}
