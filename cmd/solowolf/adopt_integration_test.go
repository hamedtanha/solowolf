package main

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/ownershipstore"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
	"github.com/hamedtanha/solowolf/internal/service"
)

func TestLiveAdoption(t *testing.T) {
	if runtime.GOOS != "linux" ||
		os.Getenv("SOLOWOLF_LAB") != "1" {
		t.Skip("requires explicit Linux lab")
	}

	const unit = "solowolf-lab-adoption.service"

	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}

	path := filepath.Join(dir, "ownership.json")

	if err := ownershipstore.Initialize(path); err != nil {
		t.Fatal(err)
	}

	before, err := systemd.Inspect(unit)
	if err != nil {
		t.Fatal(err)
	}

	id, err := before.Identity()
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("Unit: %s", id.UnitID)
	t.Logf("Fingerprint: %s", id.ConfigDigest)
	t.Logf("Before: %+v", before)

	var out, errOut bytes.Buffer

	code := adoptService(
		unit,
		path,
		strings.NewReader(unit+"\n"),
		&out,
		&errOut,
		observeIdentity,
	)

	t.Logf("CLI output:\n%s", out.String())

	if code != 0 {
		t.Fatalf("code=%d error=%s", code, errOut.String())
	}

	evidence, err := ownershipstore.ReadEvidence(path)
	if err != nil {
		t.Fatal(err)
	}

	if evidence.Resolve(id) != service.Managed {
		t.Fatal("ownership not verified")
	}

	after, err := systemd.Inspect(unit)
	if err != nil {
		t.Fatal(err)
	}

	t.Logf("After: %+v", after)

	if before != after {
		t.Fatal("service snapshot changed")
	}

	afterID, err := after.Identity()
	if err != nil || afterID != id {
		t.Fatal("service identity changed")
	}

	out.Reset()
	errOut.Reset()

	code = adoptService(
		unit,
		path,
		strings.NewReader(unit+"\n"),
		&out,
		&errOut,
		observeIdentity,
	)

	if code != 1 ||
		!strings.Contains(errOut.String(), "already managed") {
		t.Fatalf("duplicate adoption: %d %s", code, errOut.String())
	}

	t.Log("Ownership persisted and verified")
	t.Log("Duplicate adoption rejected")
	t.Log("Service snapshot unchanged")
}
