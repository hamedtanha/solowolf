package host

import (
	"context"
	"os/exec"
	"strings"
	"time"
)

type ServiceUnit struct {
	Name  string
	State string
}

type ServiceReport struct {
	Known bool
	Units []ServiceUnit
}

func ParseServiceUnits(raw string) []ServiceUnit {
	var units []ServiceUnit

	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		name := strings.ToLower(fields[0])

		if !strings.HasSuffix(name, ".service") &&
			!strings.HasSuffix(name, ".timer") {
			continue
		}

		if strings.Contains(name, "miner") ||
			strings.Contains(name, "solowolf") ||
			strings.Contains(name, "soloctl") {
			units = append(units, ServiceUnit{
				Name:  fields[0],
				State: fields[1],
			})
		}
	}

	return units
}

func ProbeServices() ServiceReport {
	ctx, cancel := context.WithTimeout(
		context.Background(), 3*time.Second,
	)
	defer cancel()

	raw, err := exec.CommandContext(
		ctx,
		"systemctl",
		"list-unit-files",
		"--type=service,timer",
		"--no-legend",
		"--no-pager",
	).Output()

	if err != nil {
		return ServiceReport{}
	}

	return ServiceReport{
		Known: true,
		Units: ParseServiceUnits(string(raw)),
	}
}
