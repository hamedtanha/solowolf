package host

import (
	"fmt"
	"strconv"
	"strings"
)

// ParseCPUList parses Linux CPU lists such as 0-3,6,8-9.
func ParseCPUList(raw string) (int, error) {
	set, err := parseCPUSet(raw)
	return len(set), err
}

func parseCPUSet(raw string) (map[int]struct{}, error) {
	seen := make(map[int]struct{})

	for _, part := range strings.Split(strings.TrimSpace(raw), ",") {
		bounds := strings.Split(part, "-")

		if len(bounds) > 2 {
			return nil, fmt.Errorf("invalid CPU range")
		}

		first, err := strconv.Atoi(bounds[0])
		if err != nil || first < 0 || first > 1048575 {
			return nil, fmt.Errorf("invalid CPU index")
		}

		last := first
		if len(bounds) == 2 {
			last, err = strconv.Atoi(bounds[1])
			if err != nil || last < first || last > 1048575 {
				return nil, fmt.Errorf("invalid CPU range")
			}
		}

		for i := first; i <= last; i++ {
			seen[i] = struct{}{}
		}
	}

	return seen, nil
}

// ParseCPUQuota parses the cgroup v2 cpu.max format.
// Zero with no error means unlimited.
func ParseCPUQuota(raw string) (float64, error) {
	fields := strings.Fields(raw)
	if len(fields) != 2 {
		return 0, fmt.Errorf("invalid cpu.max")
	}

	period, err := strconv.ParseUint(fields[1], 10, 64)
	if err != nil || period == 0 {
		return 0, fmt.Errorf("invalid CPU period")
	}

	if fields[0] == "max" {
		return 0, nil
	}

	quota, err := strconv.ParseUint(fields[0], 10, 64)
	if err != nil || quota == 0 {
		return 0, fmt.Errorf("invalid CPU quota")
	}

	return float64(quota) / float64(period), nil
}

// ParseAffinity extracts the allowed CPU count from proc status.
func ParseAffinity(raw string) (int, error) {
	set, err := parseAffinitySet(raw)
	return len(set), err
}

func parseAffinitySet(raw string) (map[int]struct{}, error) {
	for _, line := range strings.Split(raw, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == "Cpus_allowed_list" {
			return parseCPUSet(value)
		}
	}
	return nil, fmt.Errorf("CPU affinity unavailable")
}

// AvailableCPUCount counts online CPUs allowed by affinity.
func AvailableCPUCount(online, status string) (int, error) {
	active, err := parseCPUSet(online)
	if err != nil {
		return 0, err
	}

	allowed, err := parseAffinitySet(status)
	if err != nil {
		return 0, err
	}

	count := 0
	for cpu := range active {
		if _, ok := allowed[cpu]; ok {
			count++
		}
	}

	if count == 0 {
		return 0, fmt.Errorf("no online CPUs in affinity mask")
	}

	return count, nil
}

// ParseCPUFeatures returns features shared by all reported CPUs.
func ParseCPUFeatures(raw string) (map[string]bool, error) {
	var common map[string]bool

	for _, line := range strings.Split(raw, "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		if key != "flags" && key != "Features" {
			continue
		}

		current := make(map[string]bool)
		for _, feature := range strings.Fields(value) {
			current[feature] = true
		}

		if common == nil {
			common = current
			continue
		}

		for feature := range common {
			if !current[feature] {
				delete(common, feature)
			}
		}
	}

	if common == nil {
		return nil, fmt.Errorf("CPU features unavailable")
	}

	return common, nil
}
