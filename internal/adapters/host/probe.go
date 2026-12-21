package host

import (
	"fmt"
	"os"
	"runtime"

	domain "github.com/hamedtanha/solowolf/internal/host"
)

type CPUPaths struct {
	Status  string
	CPUInfo string
	Quota   string
}

type CPUReport struct {
	Platform        domain.Platform
	Capacity        domain.Capacity
	Features        map[string]bool
	AffinityKnown   bool
	RawAffinityCPUs int
	QuotaKnown      bool
	FeaturesKnown   bool
	Warnings        []string
}

func ProbeCPU(platform domain.Platform, logical int, paths CPUPaths) CPUReport {
	r := CPUReport{
		Platform: platform,
		Capacity: domain.Capacity{LogicalCPUs: logical},
	}

	if ok, reason := platform.Compatibility(); !ok {
		r.Warnings = append(r.Warnings, reason)
		return r
	}

	if raw, err := os.ReadFile(paths.Status); err == nil {
		if n, err := ParseAffinity(string(raw)); err == nil {
			r.Capacity.AffinityCPUs = n
			r.RawAffinityCPUs = n
			r.AffinityKnown = true
		}
	}

	if raw, err := os.ReadFile(paths.Quota); err == nil {
		if n, err := ParseCPUQuota(string(raw)); err == nil {
			r.Capacity.QuotaCPUs = n
			r.QuotaKnown = true
		}
	}

	if raw, err := os.ReadFile(paths.CPUInfo); err == nil {
		if features, err := ParseCPUFeatures(string(raw)); err == nil {
			r.Features = features
			r.FeaturesKnown = true
		}
	}

	for _, item := range []struct {
		known bool
		name  string
	}{
		{r.AffinityKnown, "CPU affinity"},
		{r.QuotaKnown, "CPU quota"},
		{r.FeaturesKnown, "CPU features"},
	} {
		if !item.known {
			r.Warnings = append(r.Warnings,
				fmt.Sprintf("%s unavailable", item.name))
		}
	}

	return r
}

// EffectiveCPUs refuses to report an unverified capacity.
func (r CPUReport) EffectiveCPUs() (float64, bool) {
	if !r.AffinityKnown || !r.QuotaKnown {
		return 0, false
	}

	n := r.Capacity.EffectiveCPUs()
	return n, n > 0
}

// ProbeCurrentCPU inspects the current execution environment.
func ProbeCurrentCPU() CPUReport {
	platform := domain.CurrentPlatform()

	r := ProbeCPU(
		platform,
		runtime.NumCPU(),
		CPUPaths{
			Status:  "/proc/self/status",
			CPUInfo: "/proc/cpuinfo",
		},
	)

	if ok, _ := platform.Compatibility(); !ok {
		return r
	}

	online, onlineErr := os.ReadFile("/sys/devices/system/cpu/online")
	status, statusErr := os.ReadFile("/proc/self/status")

	r.AffinityKnown = false
	r.Capacity.AffinityCPUs = 0

	if onlineErr == nil && statusErr == nil {
		if n, err := AvailableCPUCount(string(online), string(status)); err == nil {
			r.Capacity.AffinityCPUs = n
			r.AffinityKnown = true
		}
	}

	if !r.AffinityKnown {
		r.Warnings = append(r.Warnings, "online CPU intersection unavailable")
	}

	quota, err := DiscoverCPUQuota(
		"/proc/self/cgroup",
		"/proc/self/mountinfo",
	)
	if err != nil {
		return r
	}

	r.Capacity.QuotaCPUs = quota
	r.QuotaKnown = true

	warnings := make([]string, 0, len(r.Warnings))
	for _, warning := range r.Warnings {
		if warning != "CPU quota unavailable" {
			warnings = append(warnings, warning)
		}
	}
	r.Warnings = warnings

	return r
}
