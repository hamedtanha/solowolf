// Package release validates signed release metadata. It never installs software.
package release

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"regexp"
	"strings"
	"unicode"
)

const Target = "ubuntu-24.04-amd64"
const Artifact = "solowolf-linux-amd64.deb"
const MaxManifest = 64 * 1024

var versionPattern = regexp.MustCompile(`^[0-9][0-9a-z.+~]{0,62}$`)
var revisionPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

type Version struct {
	Package        string `json:"package_version"`
	Revision       string `json:"revision"`
	Engine         string `json:"engine_version"`
	EngineRevision string `json:"engine_revision"`
	Target         string `json:"target"`
}

type Change struct {
	Kind    string `json:"kind"`
	Summary string `json:"summary"`
}

type Manifest struct {
	Version

	Schema   int      `json:"schema"`
	Artifact string   `json:"artifact"`
	SHA256   string   `json:"sha256"`
	Changes  []Change `json:"changes"`
}

func (v Version) Valid() bool {
	return versionPattern.MatchString(v.Package) &&
		revisionPattern.MatchString(v.Revision) &&
		versionPattern.MatchString(v.Engine) &&
		revisionPattern.MatchString(v.EngineRevision) &&
		v.Target == Target
}

func (m Manifest) valid() bool {
	if m.Schema != 1 || !m.Version.Valid() || m.Artifact != Artifact ||
		!digestPattern.MatchString(m.SHA256) || len(m.Changes) == 0 || len(m.Changes) > 20 {
		return false
	}
	for _, c := range m.Changes {
		switch c.Kind {
		case "feature", "engine", "dependency", "security", "fix":
		default:
			return false
		}
		if strings.TrimSpace(c.Summary) == "" || len(c.Summary) > 200 ||
			strings.IndexFunc(c.Summary, unicode.IsControl) >= 0 {
			return false
		}
	}
	return true
}

// Verify authenticates the exact manifest bytes before parsing. The signature
// asset contains a hex-encoded Ed25519 signature, optionally followed by a newline.
func Verify(raw, signature []byte, key ed25519.PublicKey) (Manifest, error) {
	var m Manifest
	if len(raw) == 0 || len(raw) > MaxManifest || len(signature) > 130 ||
		len(key) != ed25519.PublicKeySize {
		return m, errors.New("invalid release metadata")
	}
	sig, err := hex.DecodeString(strings.TrimSpace(string(signature)))
	if err != nil || len(sig) != ed25519.SignatureSize || !ed25519.Verify(key, raw, sig) {
		return m, errors.New("release signature not verified")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(&m) != nil || d.Decode(new(any)) != io.EOF || !m.valid() {
		return Manifest{}, errors.New("invalid signed release manifest")
	}
	return m, nil
}

// Assess compares Debian package versions using the caller's package comparator.
// A signed older manifest or changed metadata under the same version is refused.
func Assess(installed Version, candidate Manifest, compare func(string, string) (int, error)) (string, error) {
	if !installed.Valid() || !candidate.valid() || compare == nil {
		return "", errors.New("version or platform not verified")
	}
	order, err := compare(candidate.Package, installed.Package)
	if err != nil {
		return "", err
	}
	switch {
	case order < 0:
		return "", errors.New("older manifest refused")
	case order == 0:
		if installed != candidate.Version {
			return "", errors.New("same-version component mismatch")
		}
		return "up to date", nil
	default:
		return "update available", nil
	}
}
