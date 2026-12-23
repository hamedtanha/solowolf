package host

import "math"

// Capacity describes available CPU resources.
type Capacity struct {
	LogicalCPUs  int
	AffinityCPUs int
	QuotaCPUs    float64
}

// EffectiveCPUs returns the smallest known CPU limit.
// Zero represents unknown capacity.
func (c Capacity) EffectiveCPUs() float64 {
	if c.LogicalCPUs <= 0 {
		return 0
	}

	n := float64(c.LogicalCPUs)

	if c.AffinityCPUs > 0 {
		n = math.Min(n, float64(c.AffinityCPUs))
	}

	if c.QuotaCPUs > 0 {
		n = math.Min(n, c.QuotaCPUs)
	}

	return n
}

// BudgetCPUs returns the CPU budget under an explicit ceiling.
// The ceiling must be greater than zero and at most 100.
func (c Capacity) BudgetCPUs(ceiling float64) (float64, bool) {
	n := c.EffectiveCPUs()

	if n <= 0 || !(ceiling > 0 && ceiling <= 100) {
		return 0, false
	}

	return n * ceiling / 100, true
}
