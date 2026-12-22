package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/adapters/host"
	"github.com/hamedtanha/solowolf/internal/adapters/miner"
)

func previewPlan(root string, out, errOut io.Writer) int {
	return showPlan(root, host.ProbeCurrentCPU(), out, errOut)
}

func showPlan(root string, report host.CPUReport, out, errOut io.Writer) int {
	if ok, reason := report.Platform.Compatibility(); !ok {
		fmt.Fprintln(errOut, reason)
		return 1
	}
	c, err := configstore.Load(filepath.Join(root, "solowolf", "config.json"))
	if errors.Is(err, os.ErrNotExist) {
		fmt.Fprintln(errOut, "Run solowolf setup first on this host as the same user.")
		return 1
	}
	if err != nil {
		fmt.Fprintln(errOut, "Cannot verify settings. Check the configuration and permissions.")
		return 1
	}
	n, known := report.EffectiveCPUs()
	if !known {
		fmt.Fprintln(errOut, "CPU limits unknown. Run solowolf inspect.")
		return 1
	}
	p, err := miner.BuildPlan(c, report.Capacity)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	_, err = fmt.Fprintf(out, "SoloWolf | Preview only\nPool: %s (direct TCP, no TLS)\nWorker: %s\nAlgorithm: sha256d\nEffective CPUs: %.2f\nThreads: %d\nCPU budget: %.3f CPUs (%d%%)\nProposed systemd CPUQuota: %.2f%%\nNo limits applied. No miner started.\n",
		p.Endpoint, c.Worker, n, p.Threads, p.Budget, c.CPU.LimitPercent, p.Budget*100)
	if err != nil {
		return 1
	}
	return 0
}
