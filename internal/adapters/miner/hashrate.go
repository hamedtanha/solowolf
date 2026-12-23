package miner

import (
	"math"
	"regexp"
	"strconv"
)

var totalRate = regexp.MustCompile(
	`^(?:\[[0-9]{4}-[0-9]{2}-[0-9]{2} [0-9]{2}:[0-9]{2}:[0-9]{2}\]\s+)?Total:\s+([0-9]+(?:\.[0-9]+)?)\s+([kMGT]?H)/s(?:,|$)`,
)

// ParseHashrate extracts the total local rate in hashes per second.
func ParseHashrate(line string) (float64, bool) {
	match := totalRate.FindStringSubmatch(line)
	if match == nil {
		return 0, false
	}

	rate, err := strconv.ParseFloat(match[1], 64)
	if err != nil {
		return 0, false
	}

	switch match[2] {
	case "kH":
		rate *= 1e3
	case "MH":
		rate *= 1e6
	case "GH":
		rate *= 1e9
	case "TH":
		rate *= 1e12
	}

	if math.IsInf(rate, 0) || math.IsNaN(rate) {
		return 0, false
	}

	return rate, true
}
