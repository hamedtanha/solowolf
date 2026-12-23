package main

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/host"
	"github.com/hamedtanha/solowolf/internal/adapters/miner"
	"github.com/hamedtanha/solowolf/internal/config"
	domain "github.com/hamedtanha/solowolf/internal/host"
)

func TestPlanPreview(t *testing.T) {
	root := t.TempDir()
	r := host.CPUReport{
		Platform:      domain.Platform{OS: "linux", Arch: "amd64"},
		Capacity:      domain.Capacity{LogicalCPUs: 4, AffinityCPUs: 4},
		AffinityKnown: true,
		QuotaKnown:    true,
	}
	if showPlan(root, r, io.Discard, io.Discard) == 0 {
		t.Fatal("missing settings")
	}
	const wallet = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	if setup(strings.NewReader(wallet+"\n1\n\n\ny\n"), io.Discard, io.Discard, root) != 0 {
		t.Fatal("setup failed")
	}
	for _, tc := range []struct {
		quota float64
		want  string
	}{
		{0, "Threads: 4\nCPU budget: 3.800 CPUs (95%)\nProposed systemd CPUQuota: 380.00%"},
		{0.5, "Threads: 1\nCPU budget: 0.475 CPUs (95%)\nProposed systemd CPUQuota: 47.50%"},
	} {
		r.Capacity.QuotaCPUs = tc.quota
		var out bytes.Buffer
		if showPlan(root, r, &out, io.Discard) != 0 || !strings.Contains(out.String(), tc.want) || strings.Contains(out.String(), wallet) {
			t.Fatal("unexpected preview")
		}
	}
	r.QuotaKnown = false
	if showPlan(root, r, io.Discard, io.Discard) == 0 {
		t.Fatal("accepted unknown quota")
	}
	c := config.Defaults()
	c.Wallet = wallet
	c.Worker = "lab"
	c.Pool = config.Pool{Host: "::1", Port: 3333}
	p, err := miner.BuildPlan(c, r.Capacity)
	if err != nil || strings.Join(p.Args(), " ") != "-a sha256d -t 1 -o stratum+tcp://[::1]:3333 -u "+wallet+".lab -p x --no-color" {
		t.Fatal("unexpected arguments")
	}
	c.CPU.Threads = 2
	if _, err := miner.BuildPlan(c, r.Capacity); err == nil {
		t.Fatal("accepted excessive threads")
	}
}
