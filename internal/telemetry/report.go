package telemetry

// Acceptance returns the fraction of resolved shares accepted by the pool.
// The boolean distinguishes missing evidence from a measured zero.
func (c Counts) Acceptance() (float64, bool) {
	if c.Resolved() == 0 {
		return 0, false
	}
	return float64(c.Accepted) / float64(c.Resolved()), true
}
