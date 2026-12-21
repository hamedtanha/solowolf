package main

import (
	"fmt"
	"io"

	host "github.com/hamedtanha/solowolf/internal/adapters/host"
)

func inspect(out io.Writer, r host.CPUReport) int {
	fmt.Fprintln(out, "SoloWolf | Host Inspection")
	fmt.Fprintf(out, "Platform       : %s/%s\n",
		r.Platform.OS, r.Platform.Arch)

	if ok, reason := r.Platform.Compatibility(); !ok {
		fmt.Fprintf(out, "Compatibility  : unsupported (%s)\n", reason)
		return 1
	}

	fmt.Fprintln(out, "Compatibility  : supported")
	fmt.Fprintf(out, "Logical CPUs   : %d\n", r.Capacity.LogicalCPUs)

	if r.AffinityKnown {
		fmt.Fprintf(out, "Affinity Mask  : %d CPUs\n", r.RawAffinityCPUs)
		fmt.Fprintf(out, "Allowed Online : %d CPUs\n", r.Capacity.AffinityCPUs)
	} else {
		fmt.Fprintln(out, "Affinity Mask  : unknown")
	}

	switch {
	case !r.QuotaKnown:
		fmt.Fprintln(out, "CPU Quota      : unknown")
	case r.Capacity.QuotaCPUs == 0:
		fmt.Fprintln(out, "CPU Quota      : unlimited (visible hierarchy)")
	default:
		fmt.Fprintf(out, "CPU Quota      : %.2f\n", r.Capacity.QuotaCPUs)
	}

	if n, ok := r.EffectiveCPUs(); ok {
		fmt.Fprintf(out, "Effective CPUs : %.2f\n", n)
		fmt.Fprintln(out, "CPU Ceiling    : 95% (example)")
		fmt.Fprintf(out, "CPU Budget     : %.2f\n", n*0.95)
	} else {
		fmt.Fprintln(out, "Effective CPUs : unknown")
		fmt.Fprintln(out, "CPU Budget     : unknown")
	}

	for _, feature := range []string{"aes", "avx", "avx2", "sha_ni"} {
		value := "unknown"
		if r.FeaturesKnown {
			value = "not reported"
			if r.Features[feature] {
				value = "available"
			}
		}
		fmt.Fprintf(out, "%-15s: %s\n", feature, value)
	}

	for _, warning := range r.Warnings {
		fmt.Fprintf(out, "Warning        : %s\n", warning)
	}

	fmt.Fprintln(out, "Inspection complete - read-only")

	if _, ok := r.EffectiveCPUs(); !ok || !r.FeaturesKnown {
		return 1
	}

	return 0
}

func inspectCurrent(out io.Writer) int {
	return inspect(out, host.ProbeCurrentCPU())
}
