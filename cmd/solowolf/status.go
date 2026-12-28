package main

import (
	"fmt"
	"io"
	"runtime"
	"strconv"
	"time"

	"github.com/hamedtanha/solowolf/internal/adapters/host"
	"github.com/hamedtanha/solowolf/internal/adapters/miner"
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
	return showStatus(args, out, errOut, renderRuntime)
}

func showStatus(args []string, out, errOut io.Writer, render func(io.Writer, systemd.Snapshot, miner.Observation) error) int {
	if len(args) == 0 || args[0] == "solowolf-miner.service" {
		snap, err := systemd.InspectUserMiner()
		if err == nil && snap.LoadState == "loaded" && snap.ID == "solowolf-miner.service" {
			return renderSnapshot(out, errOut, snap, func(string) (systemd.Snapshot, error) {
				return systemd.InspectUserMiner()
			}, miner.UserJournalWork, render)
		}
		if len(args) != 0 {
			fmt.Fprintln(errOut, "User miner unavailable. Check your login and solowolf provision.")
			return 1
		}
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
			fmt.Fprintln(errOut, "No matching miner service. New installation? Run solowolf setup, solowolf plan, then solowolf provision.")
			fmt.Fprintln(errOut, "Mining stays off until you confirm solowolf start. For an existing service, specify its unit.service.")
			return 1
		}
	}
	snap, work, err := sampleStatus(unit, systemd.Inspect, miner.JournalWork)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if err := render(out, snap, work); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func renderSnapshot(out, errOut io.Writer, snap systemd.Snapshot, inspect func(string) (systemd.Snapshot, error), read func(string, string) miner.Observation, render func(io.Writer, systemd.Snapshot, miner.Observation) error) int {
	snap, work, err := recheckStatus(snap, inspect, read)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	if err := render(out, snap, work); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

// sampleStatus reads and rechecks invocation-scoped evidence.
func sampleStatus(unit string, inspect func(string) (systemd.Snapshot, error), journal func(string, string) miner.Observation) (systemd.Snapshot, miner.Observation, error) {
	snap, err := inspect(unit)
	if err != nil || snap.LoadState != "loaded" || snap.ID != unit {
		return systemd.Snapshot{}, miner.Observation{}, fmt.Errorf("service unavailable or alias, specify the loaded unit ID")
	}
	return recheckStatus(snap, inspect, journal)
}

// recheckStatus uses the same service manager for the initial and final snapshot.
func recheckStatus(before systemd.Snapshot, inspect func(string) (systemd.Snapshot, error), journal func(string, string) miner.Observation) (systemd.Snapshot, miner.Observation, error) {
	if before.Runtime() != service.Running {
		return before, miner.Observation{}, nil
	}
	work := journal(before.ID, before.InvocationID)
	after, err := inspect(before.ID)
	if err != nil || after.LoadState != "loaded" || after.ID != before.ID {
		return systemd.Snapshot{}, miner.Observation{}, fmt.Errorf("service unavailable or alias, specify the loaded unit ID")
	}
	if before != after || after.InvocationID == "" {
		work = miner.Observation{}
	}
	return after, work, nil
}

func renderRuntime(out io.Writer, snap systemd.Snapshot, work miner.Observation) error {
	return renderView(out, snap, work, false)
}

func renderView(out io.Writer, snap systemd.Snapshot, work miner.Observation, interactive bool) error {
	state, process := "unknown", connection.Unknown
	switch snap.Runtime() {
	case service.Running:
		state, process = "running", connection.OK
	case service.Stopped:
		state, process = "stopped", connection.Idle
	case service.Failed:
		state, process = "failed", connection.Failed
	}
	stages := connection.Stages{Process: process}
	now := time.Now()
	pool, difficulty := "unknown", "unknown"
	rate, jobAge := "unknown", "unknown"
	if state != "running" {
		work = miner.Observation{}
	}
	if !work.JobAt.IsZero() && !work.JobAt.After(now) {
		jobAge = now.Sub(work.JobAt).Truncate(time.Second).String()
		if now.Sub(work.JobAt) <= telemetry.FreshnessLimit {
			stages.Upstream, stages.Session = connection.OK, connection.OK
			if work.Pool != "" {
				pool = work.Pool
			}
			if work.Difficulty > 0 {
				difficulty = strconv.FormatFloat(work.Difficulty, 'g', -1, 64)
			}
		}
	}
	if !work.RateAt.IsZero() && !work.RateAt.After(now) && now.Sub(work.RateAt) <= telemetry.FreshnessLimit {
		switch {
		case work.RateHPS < 1e3:
			rate = fmt.Sprintf("%g H/s", work.RateHPS)
		case work.RateHPS < 1e6:
			rate = fmt.Sprintf("%.6g kH/s", work.RateHPS/1e3)
		default:
			rate = fmt.Sprintf("%.6g MH/s", work.RateHPS/1e6)
		}
	}
	reply := "unknown"
	if !work.LastReply.IsZero() && !work.LastReply.After(now) {
		reply = now.Sub(work.LastReply).Truncate(time.Second).String() + " ago"
	}
	if interactive {
		health, link, fresh := status.Assess(now, stages, work.WorkEvidence)
		shares := "unknown"
		if c := work.Counts; c != nil {
			acceptance := "unknown"
			if n, ok := c.Acceptance(); ok {
				acceptance = fmt.Sprintf("%.1f%%", n*100)
			}
			shares = fmt.Sprintf("accepted %d   rejected %d\n              stale %d\n  Acceptance  %s   Solved %d", c.Accepted, c.Rejected, c.Stale, acceptance, c.Solved)
		}
		_, err := fmt.Fprintf(out, `  SoloWolf    %s    %s
  --------------------------------------------------------
  Service     %s    %.52s
  Connection  %s (%s)
  Pool  %s
  Route       unknown      Profile match  unknown

  Hashrate    %s
  Share diff  %s
  Work        %s    Job age  %s
  Last reply  %s

  Run shares  %s
`, health, now.Format("15:04:05"), state, fmt.Sprintf("%+q", snap.ID), link.Status, link.Stage, pool, rate, difficulty, fresh, jobAge, reply, shares)
		return err
	}
	if err := status.Render(out, now, stages, work.WorkEvidence, work.Counts); err != nil {
		return err
	}
	if c := work.Counts; c != nil {
		if _, err := fmt.Fprintf(out, "Run shares: accepted %d | stale %d | rejected %d\nSolved: %d\n", c.Accepted, c.Stale, c.Rejected, c.Solved); err != nil {
			return err
		}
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
	_, err := fmt.Fprintf(out, "Unit: %s\nPool: %s\nShare difficulty: %s\nRoute: unknown\nProfile match: unknown\nHashrate: %s\nJob age: %s\nLast reply: %s\n", name, pool, difficulty, rate, jobAge, reply)
	return err
}
