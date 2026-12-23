package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/adapters/host"
	"github.com/hamedtanha/solowolf/internal/adapters/miner"
	"github.com/hamedtanha/solowolf/internal/adapters/systemd"
)

func benchmark(root string, out, errOut io.Writer) int {
	if os.Geteuid() == 0 {
		fmt.Fprintln(errOut, "Run benchmark from your regular login without sudo.")
		return 1
	}
	r := host.ProbeCurrentCPU()
	if ok, reason := r.Platform.Compatibility(); !ok {
		fmt.Fprintln(errOut, reason)
		return 1
	}
	if _, ok := r.EffectiveCPUs(); !ok {
		fmt.Fprintln(errOut, "CPU limits unknown. Run solowolf inspect.")
		return 1
	}
	c, err := configstore.Load(filepath.Join(root, "solowolf", "config.json"))
	if err != nil {
		fmt.Fprintln(errOut, "Cannot read settings. Run solowolf setup if this is your first use.")
		return 1
	}
	p, err := miner.BuildPlan(c, r.Capacity)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	binary := "/usr/lib/solowolf/cpuminer"
	if _, err := os.Stat(binary); os.IsNotExist(err) {
		binary = "/opt/solowolf-lab/cpuminer-opt/cpuminer"
	}
	if info, err := os.Stat(binary); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		fmt.Fprintln(errOut, "SoloWolf miner executable unavailable.")
		return 1
	}
	fmt.Fprintf(out, "Offline SHA256d benchmark | 60s | %d threads | requested CPUQuota %.2f%%\n", p.Threads, p.Budget*100)
	raw, err := systemd.RunBenchmark(binary, benchmarkArgs(p.Threads), p.Budget)
	if err != nil {
		fmt.Fprintln(errOut, "Benchmark failed. Check your systemd user session and miner executable.", err)
		return 1
	}
	rate, ok := benchmarkRate(string(raw))
	if !ok {
		fmt.Fprintln(errOut, "Miner exited without a valid benchmark result.")
		return 1
	}
	fmt.Fprintf(out, "Benchmark: %.3f MH/s\n", rate/1e6)
	return 0
}

func benchmarkArgs(threads int) []string {
	return []string{"-a", "sha256d", "-t", strconv.Itoa(threads), "--benchmark", "--time-limit=60", "--no-color"}
}

func benchmarkRate(raw string) (float64, bool) {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Benchmark:") || strings.HasPrefix(line, "[") && strings.Contains(line, "] Benchmark:") {
			rate, ok := miner.ParseHashrate(strings.Replace(line, "Benchmark:", "Total:", 1))
			if !ok || rate <= 0 {
				return 0, false
			}
			return rate, true
		}
	}
	return 0, false
}
