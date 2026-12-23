package miner

import (
	"errors"
	"math"
	"net"
	"strconv"

	"github.com/hamedtanha/solowolf/internal/config"
	"github.com/hamedtanha/solowolf/internal/host"
)

// Plan describes a proposed launch. Threads alone cannot enforce the quota.
type Plan struct {
	Endpoint string
	Threads  int
	Budget   float64
	user     string
}

func BuildPlan(c config.Config, capacity host.Capacity) (Plan, error) {
	if err := c.Validate(); err != nil {
		return Plan{}, err
	}
	budget, ok := capacity.BudgetCPUs(float64(c.CPU.LimitPercent))
	if !ok || capacity.AffinityCPUs <= 0 || capacity.QuotaCPUs < 0 ||
		math.IsNaN(capacity.QuotaCPUs) || math.IsInf(capacity.QuotaCPUs, 0) || budget <= 0 {
		return Plan{}, errors.New("CPU capacity unavailable")
	}
	maxThreads := int(math.Ceil(budget))
	threads := c.CPU.Threads
	if threads == 0 {
		threads = maxThreads
	}
	if threads > maxThreads {
		return Plan{}, errors.New("requested threads exceed the CPU budget")
	}
	endpoint := net.JoinHostPort(c.Pool.Host, strconv.Itoa(c.Pool.Port))
	return Plan{Endpoint: endpoint, Threads: threads, Budget: budget, user: c.Wallet + "." + c.Worker}, nil
}

// Args contains a receiving address. Do not log it or display it in status.
func (p Plan) Args() []string {
	return []string{"-a", "sha256d", "-t", strconv.Itoa(p.Threads),
		"-o", "stratum+tcp://" + p.Endpoint, "-u", p.user,
		"-p", "x", "--no-color"}
}
