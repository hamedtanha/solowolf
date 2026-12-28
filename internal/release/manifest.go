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
	"unicode/utf8"
)

const Target = "ubuntu-24.04-amd64"
const Artifact = "solowolf-linux-amd64.deb"
const MaxManifest = 64 * 1024

var versionPattern = regexp.MustCompile(`^[0-9][0-9a-z.+~]{0,62}$`)
var revisionPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)
var digestPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)
var signaturePattern = regexp.MustCompile(`^[0-9a-f]{128}\n?$`)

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
			strings.IndexFunc(c.Summary, unicode.IsControl) >= 0 ||
			strings.ContainsRune(c.Summary, unicode.ReplacementChar) {
			return false
		}
	}
	return true
}

// exactObject rejects duplicate, missing, case-variant and unknown keys.
// The standalone installer enforces the same schema.
func exactObject(raw []byte, keys ...string) (map[string]json.RawMessage, error) {
	d := json.NewDecoder(bytes.NewReader(raw))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return nil, errors.New("expected manifest object")
	}
	allowed := make(map[string]bool, len(keys))
	for _, k := range keys {
		allowed[k] = true
	}
	values := make(map[string]json.RawMessage, len(keys))
	for d.More() {
		token, err := d.Token()
		key, ok := token.(string)
		if err != nil || !ok || !allowed[key] {
			return nil, errors.New("invalid or duplicate manifest key")
		}
		delete(allowed, key)
		var value json.RawMessage
		if err := d.Decode(&value); err != nil {
			return nil, err
		}
		values[key] = value
	}
	last, err := d.Token()
	if err != nil || last != json.Delim('}') || len(allowed) != 0 || d.Decode(new(any)) != io.EOF {
		return nil, errors.New("incomplete or invalid manifest object")
	}
	return values, nil
}

func exactManifest(raw []byte) bool {
	fields, err := exactObject(raw, "schema", "package_version", "revision",
		"engine_version", "engine_revision", "target", "artifact", "sha256", "changes")
	if err != nil {
		return false
	}
	var changes []json.RawMessage
	if json.Unmarshal(fields["changes"], &changes) != nil || len(changes) == 0 || len(changes) > 20 {
		return false
	}
	for _, change := range changes {
		if _, err := exactObject(change, "kind", "summary"); err != nil {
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
		len(key) != ed25519.PublicKeySize || !utf8.Valid(raw) || !signaturePattern.Match(signature) {
		return m, errors.New("invalid release metadata")
	}
	sig, err := hex.DecodeString(strings.TrimSuffix(string(signature), "\n"))
	if err != nil || len(sig) != ed25519.SignatureSize || !ed25519.Verify(key, raw, sig) {
		return m, errors.New("release signature not verified")
	}
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if !exactManifest(raw) || d.Decode(&m) != nil || d.Decode(new(any)) != io.EOF || !m.valid() {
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
