package systemd

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/adapters/ownershipstore"
	"github.com/hamedtanha/solowolf/internal/adapters/privatefile"
	"github.com/hamedtanha/solowolf/internal/config"
	"github.com/hamedtanha/solowolf/internal/service"
)

func stoppedIdentity(path string) (service.Identity, error) {
	s, err := InspectUserMiner()
	if err != nil {
		return service.Identity{}, err
	}
	if s.ID != minerUnit || s.FragmentPath != path || s.DropInPaths != "" || s.UnitFileState != "static" {
		return service.Identity{}, service.ErrNotManaged
	}
	if s.Runtime() != service.Stopped {
		return service.Identity{}, errors.New("stop the miner with solowolf stop before changing settings")
	}
	return s.Identity()
}

// UpdateSettings only replaces the exact stopped unit and settings previewed.
// Autostart must be off to prevent login from launching a partially updated unit.
// The caller supplies the same renderer used for initial provisioning.
func UpdateSettings(root string, old, next config.Config, render func(config.Config) ([]byte, error)) (result error) {
	if os.Geteuid() == 0 || !filepath.IsAbs(root) || render == nil || next.Validate() != nil || old.Autostart || next.Autostart {
		return service.ErrTransition
	}
	dir := filepath.Join(root, "solowolf")
	if err := privatefile.CheckDir(dir); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return err
	}
	cfg := filepath.Join(dir, "config.json")
	record := filepath.Join(dir, "user-service.json")
	unit := filepath.Join(root, "systemd", "user", minerUnit)
	if current, err := configstore.Load(cfg); err != nil || current != old {
		return service.ErrPlanChanged
	}
	if err := verifyLink(unit, old.Autostart); err != nil {
		return err
	}
	r, err := ownershipstore.Load(record)
	if err != nil {
		return err
	}
	before, err := render(old)
	if err != nil {
		return err
	}
	after, err := render(next)
	if err != nil {
		return err
	}
	id, err := stoppedIdentity(unit)
	if err != nil {
		return err
	}
	if r.Resolve(id) != service.Managed {
		return service.ErrNotManaged
	}
	oldJSON, _ := json.Marshal(old)
	newJSON, _ := json.Marshal(next)
	oldRecord, _ := json.Marshal(r)
	var undo []func() error
	defer func() {
		if result != nil {
			for i := len(undo) - 1; i >= 0; i-- {
				result = errors.Join(result, undo[i]())
			}
			if len(undo) > 0 {
				result = errors.Join(result, manager("daemon-reload"))
			}
		}
	}()
	swap := func(path string, from, to []byte) error {
		done, err := replaceExpected(dir, path, from, to)
		if done {
			undo = append(undo, func() error {
				_, err := replaceExpected(dir, path, to, from)
				return err
			})
		}
		return err
	}
	if err := swap(unit, before, after); err != nil {
		return err
	}
	if err := manager("daemon-reload"); err != nil {
		return err
	}
	updated, err := stoppedIdentity(unit)
	if err != nil {
		return err
	}
	if raw, err := readConfig(unit); err != nil || !bytes.Equal(raw, after) {
		return service.ErrPlanChanged
	}
	r.Identity = updated
	newRecord, _ := json.Marshal(r)
	if err := swap(record, oldRecord, newRecord); err != nil {
		return err
	}
	if err := swap(cfg, oldJSON, newJSON); err != nil {
		return err
	}
	if c, err := configstore.Load(cfg); err != nil || c != next {
		return service.ErrUnverified
	}
	if got, err := ownershipstore.Load(record); err != nil || got != r {
		return service.ErrUnverified
	}
	if got, err := stoppedIdentity(unit); err != nil || got != updated {
		return service.ErrUnverified
	}
	return nil
}

// Stage in the private directory, including when the unit directory is public.
func replaceExpected(dir, path string, from, to []byte) (bool, error) {
	done := false
	err := privatefile.Write(filepath.Join(dir, "stage"), to, func(src, _ string) error {
		current, err := readConfig(path)
		if err != nil || !bytes.Equal(current, from) {
			return service.ErrPlanChanged
		}
		if err := os.Rename(src, path); err != nil {
			return err
		}
		done = true
		dest, err := os.Open(filepath.Dir(path))
		if err != nil {
			return err
		}
		defer dest.Close()
		return dest.Sync()
	})
	return done, err
}
