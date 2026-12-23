package main

import (
	"strings"
	"testing"

	"github.com/hamedtanha/solowolf/internal/adapters/miner"
	"github.com/hamedtanha/solowolf/internal/config"
	"github.com/hamedtanha/solowolf/internal/host"
)

func TestUnitData(t *testing.T) {
	c := config.Defaults()
	c.Wallet = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	c.Worker = "lab"
	c.Pool = config.Pool{Host: "pool.example", Port: 3333}
	p, err := miner.BuildPlan(c, host.Capacity{LogicalCPUs: 4, AffinityCPUs: 4})
	if err != nil {
		t.Fatal(err)
	}
	data := string(unitData("/bin/miner", p))
	for _, expected := range []string{"ExecStart=/bin/miner -a sha256d -t 4 ", "CPUQuota=380.00%", "Restart=no", "Nice=19"} {
		if !strings.Contains(data, expected) {
			t.Fatal(expected)
		}
	}
	if strings.Contains(data, "[Install]") {
		t.Fatal("unexpected autostart")
	}
}
