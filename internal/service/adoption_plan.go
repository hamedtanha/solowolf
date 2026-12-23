package service

import "errors"

var (
	ErrAdoptionDrift  = errors.New("service identity changed")
	ErrAlreadyManaged = errors.New("service already managed")
)

type AdoptionPlan struct {
	identity Identity
}

func (p AdoptionPlan) Identity() Identity {
	return p.identity
}

// PlanAdoption prepares a read-only adoption preview.
func PlanAdoption(
	observed Identity,
	evidence OwnershipEvidence,
) (AdoptionPlan, error) {
	switch evidence.Resolve(observed) {
	case Unmanaged:
		return AdoptionPlan{identity: observed}, nil
	case Managed:
		return AdoptionPlan{}, ErrAlreadyManaged
	default:
		return AdoptionPlan{}, ErrOwnershipUnknown
	}
}

// Confirm validates fresh evidence and produces a proposed record.
// Persistence is the responsibility of the caller.
func (p AdoptionPlan) Confirm(
	observed Identity,
	evidence OwnershipEvidence,
	confirmed bool,
) (OwnershipRecord, error) {
	if !p.identity.Valid() {
		return OwnershipRecord{}, ErrOwnershipUnknown
	}

	if !confirmed {
		return OwnershipRecord{}, ErrConsentRequired
	}

	if p.identity != observed {
		return OwnershipRecord{}, ErrAdoptionDrift
	}

	ownership := evidence.Resolve(observed)

	if ownership == Managed {
		return OwnershipRecord{}, ErrAlreadyManaged
	}

	if _, err := Adopt(State{Ownership: ownership}, confirmed); err != nil {
		return OwnershipRecord{}, err
	}

	return OwnershipRecord{
		Version:  1,
		Identity: observed,
	}, nil
}
