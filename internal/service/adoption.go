package service

import "errors"

var (
	ErrOwnershipUnknown = errors.New("ownership is unknown")
	ErrConsentRequired  = errors.New("explicit adoption consent required")
	ErrInvalidOwnership = errors.New("invalid ownership state")
)

// Adopt computes the proposed ownership transition.
// It does not modify the underlying service.
func Adopt(s State, confirmed bool) (State, error) {
	switch s.Ownership {
	case Managed:
		return s, nil

	case Unmanaged:
		if !confirmed {
			return s, ErrConsentRequired
		}

		s.Ownership = Managed
		return s, nil

	case OwnershipUnknown:
		return s, ErrOwnershipUnknown

	default:
		return s, ErrInvalidOwnership
	}
}
