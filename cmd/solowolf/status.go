package main

import (
	"fmt"
	"io"
	"runtime"
	"time"

	"github.com/hamedtanha/solowolf/internal/adapters/host"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
	"github.com/hamedtanha/solowolf/internal/connection"
	"github.com/hamedtanha/solowolf/internal/service"
	"github.com/hamedtanha/solowolf/internal/status"
	"github.com/hamedtanha/solowolf/internal/telemetry"
)

func currentStatus(args []string, out, errOut io.Writer) int {
	if len(args) > 1 || (len(args) == 1 && !service.ValidUnitID(args[0])) {
		fmt.Fprintln(errOut, "usage: solowolf status [unit.service]")
		return 2
	}
	if runtime.GOOS != "linux" {
		fmt.Fprintln(errOut, "live status requires Linux")
		return 1
	}
	var unit string
	if len(args) == 1 {
		unit = args[0]
	} else {
		report := host.ProbeServices()
		if !report.Known {
			fmt.Fprintln(errOut, "service discovery unavailable")
			return 1
		}
		for _, candidate := range report.Units {
			if !service.ValidUnitID(candidate.Name) {
				continue
			}
			if unit != "" {
				fmt.Fprintln(errOut, "multiple matches, specify a unit.service")
				return 1
			}
			unit = candidate.Name
		}
		if unit == "" {
			fmt.Fprintln(errOut, "no matching service, specify a unit.service")
			return 1
		}
	}
	snap, err := systemd.Inspect(unit)
	if err != nil || snap.LoadState != "loaded" || snap.ID != unit {
		fmt.Fprintln(errOut, "service unavailable or alias, specify the loaded unit ID")
		return 1
	}
	if err := renderRuntime(out, snap); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func renderRuntime(out io.Writer, snap systemd.Snapshot) error {
	state, process := "unknown", connection.Unknown
	switch snap.Runtime() {
	case service.Running:
		state, process = "running", connection.OK
	case service.Stopped:
		state, process = "stopped", connection.Failed
	case service.Failed:
		state, process = "failed", connection.Failed
	}
	stages := connection.Stages{Process: process}
	if err := status.Render(out, time.Now(), stages, telemetry.WorkEvidence{}, nil); err != nil {
		return err
	}
	if _, err := fmt.Fprintf(out, "Service: %s\n", state); err != nil {
		return err
	}
	name := fmt.Sprintf("%+q", snap.ID)
	for len(name) > 74 {
		if _, err := fmt.Fprintf(out, "Unit: %s\n", name[:74]); err != nil {
			return err
		}
		name = name[74:]
	}
	_, err := fmt.Fprintf(out, "Unit: %s\nPool: unknown\nRoute: unknown\nProfile match: unknown\nHashrate: unknown\nJob age: unknown\nLast reply: unknown\n", name)
	return err
}
