package main

import (
	"fmt"
	"io"
	"os"

	"github.com/hamedtanha/solowolf/internal/adapters/replaystore"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "dashboard" {
		if len(args) > 0 {
			args = args[1:]
		}
		os.Exit(dashboard(args, os.Stdin, os.Stdout, os.Stderr))
	}
	os.Exit(run(args, os.Stdout, os.Stderr))
}

func run(args []string, out, errOut io.Writer) int {
	if len(args) > 0 && args[0] == "version" {
		return showVersion(args[1:], out, errOut)
	}
	if len(args) > 0 && args[0] == "update" {
		return checkUpdate(args[1:], out, errOut)
	}
	if len(args) > 0 && args[0] == "autostart" {
		return autostart(args[1:], os.Stdin, out, errOut)
	}
	if len(args) == 1 {
		switch args[0] {
		case "configure":
			return configure(os.Stdin, out, errOut)
		case "provision":
			return provision(os.Stdin, out, errOut)
		case "start", "stop", "restart":
			return controlCurrent(args[0], os.Stdin, out, errOut)
		}
	}
	if len(args) == 1 && (args[0] == "setup" || args[0] == "plan" || args[0] == "benchmark") {
		root, err := os.UserConfigDir()
		if err != nil {
			fmt.Fprintln(errOut, "User configuration directory unavailable.")
			return 1
		}
		if args[0] == "benchmark" {
			return benchmark(root, out, errOut)
		}
		if args[0] == "plan" {
			return previewPlan(root, out, errOut)
		}
		return setupCurrent(os.Stdin, out, errOut, root)
	}

	if len(args) > 0 && args[0] == "status" {
		return currentStatus(args[1:], out, errOut)
	}

	if len(args) == 2 && args[0] == "adopt" {
		return adoptCurrent(args[1], os.Stdin, out, errOut)
	}

	if len(args) == 1 && args[0] == "inspect" {
		return inspectCurrent(out)
	}

	if len(args) != 2 || args[0] != "replay-status" {
		fmt.Fprintln(errOut, "usage: solowolf version [--json] | update check | dashboard [unit.service] | setup | plan | benchmark | autostart <on|off|status> | configure | provision | start | stop | restart | inspect | status [unit.service] | adopt <unit.service> | replay-status <offline-snapshot>")
		return 2
	}
	s, err := replaystore.LoadExisting(args[1])
	if err != nil {
		fmt.Fprintln(errOut, "snapshot unreadable")
		return 1
	}
	c := s.State.Total
	fmt.Fprintln(out, "SoloWolf | offline replay")
	fmt.Fprintf(out, "Resolved: %d | Accepted: %d | Rejected: %d | Stale: %d | Solved: %d\n", c.Resolved(), c.Accepted, c.Rejected, c.Stale, c.Solved)
	if rate, ok := c.Acceptance(); ok {
		fmt.Fprintf(out, "Acceptance: %.1f%%\n", rate*100)
	} else {
		fmt.Fprintln(out, "Acceptance: unknown")
	}
	fmt.Fprintf(out, "Unresolved: %d | Coverage gaps: %d\n", s.State.Unresolved, s.State.Gaps)
	return 0
}
