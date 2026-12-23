package systemd

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hamedtanha/solowolf/internal/service"
)

type Snapshot struct {
	InvocationID     string
	ID               string
	LoadState        string
	ActiveState      string
	SubState         string
	MainPID          uint64
	UnitFileState    string
	FragmentPath     string
	DropInPaths      string
	NeedDaemonReload string
}

func ParseSnapshot(raw string) (Snapshot, error) {
	values := make(map[string]string)

	for _, line := range strings.Split(raw, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		if _, exists := values[key]; exists {
			return Snapshot{}, fmt.Errorf(
				"duplicate property: %s", key,
			)
		}

		values[key] = value
	}

	for _, key := range []string{
		"Id", "LoadState", "ActiveState", "SubState",
		"MainPID", "UnitFileState", "FragmentPath",
		"DropInPaths", "NeedDaemonReload",
	} {
		if _, ok := values[key]; !ok {
			return Snapshot{}, fmt.Errorf(
				"missing property: %s", key,
			)
		}
	}

	pid, err := strconv.ParseUint(values["MainPID"], 10, 64)
	if err != nil {
		return Snapshot{}, fmt.Errorf("invalid MainPID: %w", err)
	}

	if values["Id"] == "" ||
		values["LoadState"] == "" ||
		values["ActiveState"] == "" ||
		values["SubState"] == "" {
		return Snapshot{}, fmt.Errorf("incomplete unit identity or state")
	}

	return Snapshot{
		InvocationID:     values["InvocationID"],
		ID:               values["Id"],
		LoadState:        values["LoadState"],
		ActiveState:      values["ActiveState"],
		SubState:         values["SubState"],
		MainPID:          pid,
		UnitFileState:    values["UnitFileState"],
		FragmentPath:     values["FragmentPath"],
		DropInPaths:      values["DropInPaths"],
		NeedDaemonReload: values["NeedDaemonReload"],
	}, nil
}

// Inspect reads service properties without modifying the unit.
func Inspect(unit string) (Snapshot, error) {
	return inspectUnit(unit, "--system")
}

func inspectUnit(unit, scope string) (Snapshot, error) {
	if !service.ValidUnitID(unit) {
		return Snapshot{}, fmt.Errorf("invalid service unit")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 3*time.Second,
	)
	defer cancel()

	raw, err := exec.CommandContext(
		ctx,
		"systemctl", scope,
		"--no-pager",
		"show",
		"--all",
		"--property=Id,LoadState,ActiveState,SubState,MainPID,UnitFileState,FragmentPath,DropInPaths,NeedDaemonReload,InvocationID",
		"--",
		unit,
	).Output()

	if err != nil {
		return Snapshot{}, fmt.Errorf("inspect service: %w", err)
	}

	return ParseSnapshot(string(raw))
}

func InspectUserMiner() (Snapshot, error) {
	return inspectUnit(minerUnit, "--user")
}
