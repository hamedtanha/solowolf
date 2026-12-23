package systemd

import (
	"fmt"
	"strings"

	"github.com/hamedtanha/solowolf/internal/service"
)

// Identity derives an observed identity from unit files.
// It does not grant management authorization.
func (s Snapshot) Identity() (service.Identity, error) {
	if s.LoadState != "loaded" {
		return service.Identity{}, fmt.Errorf("unit not loaded")
	}

	if s.NeedDaemonReload != "no" {
		return service.Identity{}, fmt.Errorf("configuration synchronization not confirmed")
	}

	// Escaped or quoted paths are not supported yet.
	if strings.ContainsAny(s.DropInPaths, "\\\"'") {
		return service.Identity{}, fmt.Errorf("unsupported drop-in path encoding")
	}

	digest, err := Fingerprint(
		s.FragmentPath,
		strings.Fields(s.DropInPaths),
	)
	if err != nil {
		return service.Identity{}, err
	}

	id := service.Identity{
		UnitID:       s.ID,
		FragmentPath: s.FragmentPath,
		ConfigDigest: digest,
	}

	if !id.Valid() {
		return service.Identity{}, fmt.Errorf("invalid observed identity")
	}

	return id, nil
}
