package main

import (
	"bufio"
	"fmt"
	"io"
	"runtime"

	"github.com/hamedtanha/solowolf/internal/adapters/ownershipstore"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
	"github.com/hamedtanha/solowolf/internal/service"
)

const ownershipPath = "/var/lib/solowolf/ownership.json"

func observeIdentity(unit string) (service.Identity, error) {
	snapshot, err := systemd.Inspect(unit)
	if err != nil {
		return service.Identity{}, err
	}

	if snapshot.ID != unit {
		return service.Identity{}, fmt.Errorf("unit identity mismatch")
	}

	return snapshot.Identity()
}

func adoptCurrent(
	unit string,
	in io.Reader,
	out, errOut io.Writer,
) int {
	if runtime.GOOS != "linux" {
		fmt.Fprintln(errOut, "adoption requires Linux")
		return 1
	}

	return adoptService(
		unit,
		ownershipPath,
		in,
		out,
		errOut,
		observeIdentity,
	)
}

func adoptService(
	unit, path string,
	in io.Reader,
	out, errOut io.Writer,
	observe func(string) (service.Identity, error),
) int {
	if !service.ValidUnitID(unit) {
		fmt.Fprintln(errOut, "invalid service unit")
		return 2
	}

	id, err := observe(unit)
	if err != nil {
		fmt.Fprintln(errOut, "inspection failed:", err)
		return 1
	}

	if id.UnitID != unit {
		fmt.Fprintln(errOut, "unit identity mismatch")
		return 1
	}

	evidence, err := ownershipstore.ReadEvidence(path)
	if err != nil {
		fmt.Fprintln(errOut, "ownership unavailable:", err)
		return 1
	}

	plan, err := service.PlanAdoption(id, evidence)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}

	fmt.Fprintln(out, "SoloWolf | Service Adoption")
	fmt.Fprintln(out)
	fmt.Fprintf(out, "Unit          : %s\n", id.UnitID)
	fmt.Fprintf(out, "Configuration : %s\n", id.FragmentPath)
	fmt.Fprintf(out, "Fingerprint   : %s\n", id.ConfigDigest)
	fmt.Fprintln(out, "Ownership     : unmanaged")
	fmt.Fprintln(out)
	fmt.Fprintln(out, "No service will be started, stopped or restarted.")
	fmt.Fprintln(out)
	fmt.Fprintf(out, "Type %s to confirm: ", unit)

	scanner := bufio.NewScanner(in)

	if !scanner.Scan() || scanner.Text() != unit {
		fmt.Fprintln(errOut, "adoption cancelled")
		return 1
	}

	if err := ownershipstore.CommitAdoption(
		path, plan, true, observe,
	); err != nil {
		fmt.Fprintln(errOut, "adoption failed:", err)
		return 1
	}

	fmt.Fprintln(out, "Ownership registered and verified.")
	fmt.Fprintln(out, "Service runtime unchanged.")

	return 0
}
