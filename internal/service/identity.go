package service

import (
	"encoding/hex"
	"path/filepath"
	"strings"
)

type Identity struct {
	UnitID       string `json:"unit_id"`
	FragmentPath string `json:"fragment_path"`
	ConfigDigest string `json:"config_digest"`
}

func ValidUnitID(unit string) bool {
	return strings.HasSuffix(unit, ".service") &&
		unit != ".service" &&
		!strings.HasPrefix(unit, "-") &&
		!strings.ContainsAny(unit, "/ \t\r\n*?[]") &&
		!strings.ContainsRune(unit, 0)
}

func (i Identity) Valid() bool {
	if !ValidUnitID(i.UnitID) {
		return false
	}

	if !filepath.IsAbs(i.FragmentPath) ||
		filepath.Clean(i.FragmentPath) != i.FragmentPath ||
		strings.ContainsRune(i.FragmentPath, 0) {
		return false
	}

	digest, err := hex.DecodeString(i.ConfigDigest)
	return err == nil && len(digest) == 32
}

type OwnershipRecord struct {
	Version  int      `json:"version"`
	Identity Identity `json:"identity"`
}

func (r OwnershipRecord) Resolve(observed Identity) Ownership {
	if r.Version != 1 ||
		!r.Identity.Valid() ||
		!observed.Valid() ||
		r.Identity != observed {
		return OwnershipUnknown
	}

	return Managed
}
