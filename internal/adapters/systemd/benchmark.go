package systemd

import (
	"context"
	"fmt"
	"os/exec"
	"time"
)

func benchmarkUnit(budget float64) []string {
	return []string{
		"--user", "--quiet", "--wait", "--pipe", "--collect",
		"--unit=solowolf-benchmark.service",
		fmt.Sprintf("--property=CPUQuota=%.2f%%", budget*100),
		"--property=CPUWeight=10", "--property=Nice=19",
		"--property=RuntimeMaxSec=90", "--property=TimeoutStopSec=5",
		"--property=NoNewPrivileges=yes", "--property=RestrictAddressFamilies=AF_UNIX",
		"--",
	}
}

// RunBenchmark uses a transient user unit. Never retry without the limits.
func RunBenchmark(binary string, args []string, budget float64) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()
	unit := append(benchmarkUnit(budget), binary)
	cmd := exec.CommandContext(ctx, "/usr/bin/systemd-run", append(unit, args...)...)
	cmd.WaitDelay = 2 * time.Second
	return cmd.CombinedOutput()
}
