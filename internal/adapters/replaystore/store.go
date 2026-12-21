// Package replaystore provides an offline, single-writer checkpoint adapter.
// It is a test-stage adapter, not the production SQLite history store.
package replaystore

import (
	"encoding/gob"
	"errors"
	"os"
	"path/filepath"

	"github.com/hamedtanha/solowolf/internal/telemetry"
)

type Snapshot struct {
	Version    uint32
	Checkpoint string
	State      *telemetry.State
}

func Load(path string) (Snapshot, error) {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Snapshot{Version: 1, State: telemetry.NewState()}, nil
	}
	if err != nil {
		return Snapshot{}, err
	}
	defer f.Close()
	var s Snapshot
	if err := gob.NewDecoder(f).Decode(&s); err != nil {
		return Snapshot{}, err
	}
	if s.Version != 1 || s.State == nil || s.State.Seen == nil || s.State.Pending == nil || s.State.Resolved == nil || s.State.Intervals == nil {
		return Snapshot{}, errors.New("invalid or unsupported replay snapshot")
	}
	return s, nil
}

// Commit replaces state and checkpoint together. Callers must serialize writers.
// If directory sync fails after rename, reload before attempting another commit.
func Commit(path, expected, next string, events []telemetry.Event) (Snapshot, error) {
	s, err := Load(path)
	if err != nil {
		return Snapshot{}, err
	}
	if s.Checkpoint != expected {
		return Snapshot{}, errors.New("checkpoint conflict")
	}
	s.State.Apply(events)
	s.Checkpoint = next
	dir := filepath.Dir(path)
	f, err := os.CreateTemp(dir, ".replay-*")
	if err != nil {
		return Snapshot{}, err
	}
	defer os.Remove(f.Name())
	err = gob.NewEncoder(f).Encode(s)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return Snapshot{}, err
	}
	if closeErr != nil {
		return Snapshot{}, closeErr
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return Snapshot{}, err
	}
	d, err := os.Open(dir)
	if err != nil {
		return Snapshot{}, err
	}
	defer d.Close()
	if err := d.Sync(); err != nil {
		return Snapshot{}, err
	}
	return s, nil
}
