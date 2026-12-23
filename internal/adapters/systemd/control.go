package systemd

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/hamedtanha/solowolf/internal/adapters/ownershipstore"
	"github.com/hamedtanha/solowolf/internal/adapters/privatefile"
	"github.com/hamedtanha/solowolf/internal/service"
)

// UserControl uses a dedicated per-user ownership record, never a system record.
type UserControl struct {
	RecordPath string
	Revision   func() (string, error)
	ReadOnly   bool
}

func (c UserControl) Preview(action service.Action) (service.ControlPlan, error) {
	o, err := c.observe("solowolf-miner.service")
	if err != nil {
		return service.ControlPlan{}, err
	}
	return service.PlanControl(o, action)
}

func (c UserControl) observe(unit string) (service.Observation, error) {
	var o service.Observation
	if os.Geteuid() == 0 || c.ReadOnly {
		return o, service.ErrReadOnly
	}
	if c.Revision == nil {
		return o, service.ErrTransition
	}
	evidence, err := ownershipstore.ReadEvidence(c.RecordPath)
	if err != nil {
		return o, err
	}
	rev, err := c.Revision()
	if err != nil {
		return o, err
	}
	s, err := inspectUnit(unit, "--user")
	if err != nil {
		return o, err
	}
	if s.ID != unit {
		return o, service.ErrNotManaged
	}
	id, err := s.Identity()
	if err != nil {
		return o, err
	}
	return service.Observation{
		Identity:   id,
		Evidence:   evidence,
		Runtime:    s.Runtime(),
		Invocation: s.InvocationID,
		Revision:   rev,
	}, nil
}

func (c UserControl) Apply(p service.ControlPlan, confirmed bool) error {
	return c.apply("solowolf-miner.service", p, confirmed)
}

func (c UserControl) apply(unit string, p service.ControlPlan, confirmed bool) error {
	if !confirmed {
		return service.ErrNotConfirmed
	}
	if c.ReadOnly || os.Geteuid() == 0 {
		return service.ErrReadOnly
	}
	dir := filepath.Dir(c.RecordPath)
	if err := privatefile.CheckDir(dir); err != nil {
		return err
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	if err := syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("cannot lock service state: %w", err)
	}
	before, err := c.observe(unit)
	if err != nil {
		return err
	}
	action, err := p.Confirm(before, true)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	runErr := exec.CommandContext(ctx, "systemctl", "--user", "--no-ask-password", string(action), "--", unit).Run()
	after, err := c.observe(unit)
	if err != nil {
		return errors.Join(service.ErrUnverified, err, runErr)
	}
	return errors.Join(runErr, p.Verify(after))
}
