package systemd

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/hamedtanha/solowolf/internal/adapters/ownershipstore"
	"github.com/hamedtanha/solowolf/internal/adapters/privatefile"
	"github.com/hamedtanha/solowolf/internal/service"
)

const minerUnit = "solowolf-miner.service"

func manager(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...).Run()
}

func absent() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, "systemctl", "--user", "show", "-p", "LoadState", "--value", minerUnit).Output()
	var exit *exec.ExitError
	if err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 4) {
		return err
	}
	if strings.TrimSpace(string(raw)) != "not-found" {
		return errors.New("user service already exists or its absence cannot be verified")
	}
	return nil
}

// VerifyInstalledUnit compares a bounded, opened regular file to the current plan.
// A mismatched autostart state also prevents a new start or restart.
func VerifyInstalledUnit(root string, want []byte, autostart bool) error {
	if !filepath.IsAbs(root) {
		return service.ErrTransition
	}
	unit := filepath.Join(root, "systemd", "user", minerUnit)
	got, err := readConfig(unit)
	if err != nil || !bytes.Equal(got, want) {
		return errors.New("installed service differs from current plan")
	}
	return verifyLink(unit, autostart)
}

// Provision publishes only a new, inactive unit under the same lock as Apply.
func Provision(root string, preview []byte, render func() ([]byte, error)) error {
	if os.Geteuid() == 0 || !filepath.IsAbs(root) || len(preview) == 0 || render == nil {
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
	record := filepath.Join(dir, "user-service.json")
	if _, err := os.Lstat(record); !os.IsNotExist(err) {
		return service.ErrServiceExists
	}
	if err := absent(); err != nil {
		return err
	}
	data, err := render()
	if err != nil || !bytes.Equal(data, preview) {
		return service.ErrPlanChanged
	}
	units := filepath.Join(root, "systemd", "user")
	if err := os.MkdirAll(units, 0700); err != nil {
		return err
	}
	path := filepath.Join(units, minerUnit)
	if err := verifyLink(path, false); err != nil {
		return err
	}
	return publishUnit(path, record, data)
}

func publishUnit(path, record string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".solowolf-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, err := f.Write(data); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Link(f.Name(), path); err != nil {
		return err
	}
	saved := false
	defer func() {
		if !saved {
			a, e := os.Lstat(path)
			b, e2 := os.Lstat(f.Name())
			if e == nil && e2 == nil && os.SameFile(a, b) {
				if _, err := os.Lstat(record); os.IsNotExist(err) {
					os.Remove(path)
					manager("daemon-reload")
				}
			}
		}
	}()
	if err := manager("daemon-reload"); err != nil {
		return err
	}
	s, err := inspectUnit(minerUnit, "--user")
	if err != nil || s.ID != minerUnit || s.FragmentPath != path || s.DropInPaths != "" ||
		s.Runtime() != service.Stopped || s.UnitFileState != "static" {
		return service.ErrUnverified
	}
	id, err := s.Identity()
	if err != nil {
		return err
	}
	raw, err := readConfig(path)
	if err != nil || !bytes.Equal(raw, data) {
		return service.ErrPlanChanged
	}
	r := service.OwnershipRecord{Version: 1, Identity: id}
	if err := ownershipstore.Save(record, r); err != nil {
		return err
	}
	saved = true
	if got, err := ownershipstore.Load(record); err != nil || got != r {
		return service.ErrUnverified
	}
	return nil
}
