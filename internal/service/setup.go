package service

import "errors"

type Presence uint8

const (
	PresenceUnknown Presence = iota
	Absent
	Present
)

var (
	ErrPresenceUnknown = errors.New("service presence is unknown")
	ErrServiceExists   = errors.New("existing service requires adoption")
	ErrInvalidPresence = errors.New("invalid service presence")
)

// PlanSetup returns the intended state after a successful
// fresh installation. It does not install or start anything.
func PlanSetup(p Presence) (State, error) {
	switch p {
	case Absent:
		return State{
			Ownership: Managed,
			Runtime:   Stopped,
		}, nil

	case Present:
		return State{}, ErrServiceExists

	case PresenceUnknown:
		return State{}, ErrPresenceUnknown

	default:
		return State{}, ErrInvalidPresence
	}
}
