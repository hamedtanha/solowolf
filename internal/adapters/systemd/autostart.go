package systemd

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/hamedtanha/solowolf/internal/adapters/configstore"
	"github.com/hamedtanha/solowolf/internal/adapters/ownershipstore"
	"github.com/hamedtanha/solowolf/internal/adapters/privatefile"
	"github.com/hamedtanha/solowolf/internal/config"
	"github.com/hamedtanha/solowolf/internal/service"
)

type AutoState struct {
	settings config.Config
	identity service.Identity
	root     string
	Linger   string
}

func (s AutoState) Enabled() bool { return s.settings.Autostart }

func linger() string {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "loginctl", "show-user", strconv.Itoa(os.Geteuid()), "-p", "Linger", "--value").Output()
	if v := strings.TrimSpace(string(raw)); err == nil && (v == "yes" || v == "no") {
		return v
	}
	return "unknown"
}

func autoLink(unit string) string {
	return filepath.Join(filepath.Dir(unit), "default.target.wants", minerUnit)
}

func verifyLink(unit string, enabled bool) error {
	target, err := os.Readlink(autoLink(unit))
	if !enabled && os.IsNotExist(err) || enabled && err == nil && target == unit {
		return nil
	}
	return errors.New("autostart link and saved settings disagree")
}

func ReadAuto(root string) (AutoState, error) {
	if os.Geteuid() == 0 || !filepath.IsAbs(root) {
		return AutoState{}, service.ErrReadOnly
	}
	dir := filepath.Join(root, "solowolf")
	unit := filepath.Join(root, "systemd", "user", minerUnit)
	c, err := configstore.Load(filepath.Join(dir, "config.json"))
	if err != nil {
		return AutoState{}, err
	}
	record, err := ownershipstore.Load(filepath.Join(dir, "user-service.json"))
	if err != nil {
		return AutoState{}, err
	}
	s, err := InspectUserMiner()
	if err != nil {
		return AutoState{}, err
	}
	id, err := s.Identity()
	if err != nil || id.UnitID != minerUnit || id.FragmentPath != unit || record.Resolve(id) != service.Managed {
		return AutoState{}, service.ErrNotManaged
	}
	if err := verifyLink(unit, c.Autostart); err != nil {
		return AutoState{}, err
	}
	if c.Autostart && s.UnitFileState != "enabled" || !c.Autostart && s.UnitFileState != "static" {
		return AutoState{}, service.ErrUnverified
	}
	return AutoState{c, id, root, linger()}, nil
}

func setLink(unit string, on bool) error {
	if err := verifyLink(unit, !on); err != nil {
		return err
	}
	link := autoLink(unit)
	if on {
		if err := os.MkdirAll(filepath.Dir(link), 0700); err != nil {
			return err
		}
		return os.Symlink(unit, link)
	}
	return os.Remove(link)
}

// Apply changes only the user's default target dependency, never login policy.
func (s AutoState) Apply(on, confirmed bool) (result error) {
	if !confirmed {
		return service.ErrNotConfirmed
	}
	if !filepath.IsAbs(s.root) || s.Enabled() == on {
		return service.ErrTransition
	}
	dir := filepath.Join(s.root, "solowolf")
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
	if live, err := ReadAuto(s.root); err != nil || live != s {
		return service.ErrPlanChanged
	}
	unit := s.identity.FragmentPath
	cfg := filepath.Join(dir, "config.json")
	next := s.settings
	next.Autostart = on
	oldData, _ := json.Marshal(s.settings)
	newData, _ := json.Marshal(next)
	undo, err := changeAutoFiles(dir, unit, cfg, oldData, newData, on)
	defer func() {
		if result != nil {
			result = errors.Join(result, undo(), manager("daemon-reload"))
		}
	}()
	if err != nil {
		return err
	}
	if err := manager("daemon-reload"); err != nil {
		return err
	}
	want := s
	want.settings = next
	if got, err := ReadAuto(s.root); err != nil || got != want {
		return service.ErrUnverified
	}
	return nil
}

// changeAutoFiles orders edits so an interrupted single step always leaves the
// autostart link absent. Enabling publishes settings first; disabling removes
// the link first. A mismatch requires explicit recovery, not an automatic start.
func changeAutoFiles(dir, unit, cfg string, oldData, newData []byte, on bool) (func() error, error) {
	var done, linked bool
	undo := func() error {
		// Undo enabling by removing the link before reverting settings.
		if on && linked {
			if err := setLink(unit, false); err != nil {
				return err
			}
		}
		if done {
			if _, err := replaceExpected(dir, cfg, newData, oldData); err != nil {
				return err
			}
		}
		// Undo disabling only after settings have been restored.
		if !on && linked {
			current, err := readConfig(cfg)
			if err != nil || !bytes.Equal(current, oldData) {
				return service.ErrPlanChanged
			}
			return setLink(unit, true)
		}
		return nil
	}
	if !on {
		if err := setLink(unit, false); err != nil {
			return undo, err
		}
		linked = true
	}
	var err error
	done, err = replaceExpected(dir, cfg, oldData, newData)
	if err != nil {
		return undo, err
	}
	if on {
		if err := setLink(unit, true); err != nil {
			return undo, err
		}
		linked = true
	}
	return undo, nil
}
