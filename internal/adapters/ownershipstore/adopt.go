package ownershipstore

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"

	"github.com/hamedtanha/solowolf/internal/service"
)

var (
	ErrObservationRequired = errors.New("live identity reader required")
	ErrVerificationFailed  = errors.New("ownership verification failed")
	ErrOutcomeUnknown      = errors.New("ownership persistence outcome unknown")
)

// CommitAdoption serializes adoption within a private directory.
// All replacement writers must cooperate with this lock.
func CommitAdoption(
	path string,
	plan service.AdoptionPlan,
	confirmed bool,
	observe func(string) (service.Identity, error),
) error {
	if !confirmed {
		return service.ErrConsentRequired
	}

	if !plan.Identity().Valid() {
		return service.ErrOwnershipUnknown
	}

	if observe == nil {
		return ErrObservationRequired
	}

	dir := filepath.Dir(path)

	if err := checkDir(dir); err != nil {
		return err
	}

	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()

	fd := int(d.Fd())

	if err := syscall.Flock(fd, syscall.LOCK_EX); err != nil {
		return err
	}
	defer syscall.Flock(fd, syscall.LOCK_UN)

	evidence, err := ReadEvidence(path)
	if err != nil {
		return err
	}

	observed, err := observe(plan.Identity().UnitID)
	if err != nil {
		return err
	}

	record, err := plan.Confirm(observed, evidence, confirmed)
	if err != nil {
		return err
	}

	published := false

	err = writeRecord(path, record, func(src, dst string) error {
		if err := os.Rename(src, dst); err != nil {
			return err
		}

		published = true
		return nil
	})

	if err != nil {
		if published {
			return fmt.Errorf("%w: %w", ErrOutcomeUnknown, err)
		}
		return err
	}

	saved, err := Load(path)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrOutcomeUnknown, err)
	}

	if saved != record {
		return ErrVerificationFailed
	}

	return nil
}
