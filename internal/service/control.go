package service

import "errors"

type Action string

const (
	Start   Action = "start"
	Stop    Action = "stop"
	Restart Action = "restart"
)

var (
	ErrReadOnly      = errors.New("service controls are read-only")
	ErrNotManaged    = errors.New("verified ownership required")
	ErrTransition    = errors.New("invalid service transition")
	ErrPlanChanged   = errors.New("service or settings changed, preview again")
	ErrNotConfirmed  = errors.New("service change cancelled")
	ErrUnverified    = errors.New("service outcome unknown")
	ErrRuntimeFailed = errors.New("service failed")
)

// Observation binds the settings revision to one observed service instance.
type Observation struct {
	Identity   Identity
	Evidence   OwnershipEvidence
	Runtime    Runtime
	Invocation string
	Revision   string
	ReadOnly   bool
}

type ControlPlan struct {
	before Observation
	action Action
	target Runtime
}

func (p ControlPlan) Preview() (Action, Runtime, Runtime) {
	return p.action, p.before.Runtime, p.target
}

func PlanControl(o Observation, action Action) (ControlPlan, error) {
	if o.ReadOnly {
		return ControlPlan{}, ErrReadOnly
	}
	if o.Evidence.Resolve(o.Identity) != Managed {
		return ControlPlan{}, ErrNotManaged
	}
	if o.Revision == "" || (o.Runtime == Running && o.Invocation == "") {
		return ControlPlan{}, ErrTransition
	}
	target := Running
	switch {
	case action == Start && (o.Runtime == Stopped || o.Runtime == Failed):
	case action == Restart && o.Runtime == Running:
	case action == Stop && o.Runtime == Running:
		target = Stopped
	default:
		return ControlPlan{}, ErrTransition
	}
	return ControlPlan{o, action, target}, nil
}

// Confirm must use a fresh observation under the local writer lock.
func (p ControlPlan) Confirm(current Observation, consent bool) (Action, error) {
	if !consent {
		return "", ErrNotConfirmed
	}
	fresh, err := PlanControl(current, p.action)
	if err != nil {
		return "", err
	}
	if fresh != p {
		return "", ErrPlanChanged
	}
	return p.action, nil
}

// Verify checks runtime evidence only. A successful command is insufficient.
func (p ControlPlan) Verify(after Observation) error {
	if p.action == "" || after.Identity != p.before.Identity ||
		after.Evidence.Resolve(after.Identity) != Managed || after.Revision != p.before.Revision {
		return ErrUnverified
	}
	if after.Runtime == Failed {
		return ErrRuntimeFailed
	}
	if after.Runtime != p.target {
		return ErrUnverified
	}
	if p.target == Running && (after.Invocation == "" || after.Invocation == p.before.Invocation) {
		return ErrUnverified
	}
	return nil
}
