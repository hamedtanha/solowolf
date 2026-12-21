package systemd

import "github.com/hamedtanha/solowolf/internal/service"

// Runtime translates observed systemd state into domain state.
// It does not infer management ownership.
func (s Snapshot) Runtime() service.Runtime {
	if s.LoadState != "loaded" {
		return service.RuntimeUnknown
	}

	switch s.ActiveState {
	case "active":
		if s.SubState == "running" && s.MainPID > 0 {
			return service.Running
		}

	case "inactive":
		if s.SubState == "dead" && s.MainPID == 0 {
			return service.Stopped
		}

	case "failed":
		return service.Failed
	}

	return service.RuntimeUnknown
}
