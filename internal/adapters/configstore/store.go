// Package configstore persists validated setup settings in a private directory.
package configstore

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"

	"github.com/hamedtanha/solowolf/internal/adapters/privatefile"
	"github.com/hamedtanha/solowolf/internal/config"
)

const maxSize = 4096

var ErrInvalid = errors.New("invalid SoloWolf configuration")

// Create never replaces a previous setup. The caller supplies a trusted path.
func Create(path string, c config.Config) error {
	if err := c.Validate(); err != nil {
		return err
	}
	data, err := json.Marshal(c)
	if err != nil || len(data) > maxSize {
		return ErrInvalid
	}
	return privatefile.Write(path, data, os.Link)
}

// Load accepts only the complete representation emitted by Create.
func Load(path string) (config.Config, error) {
	data, err := privatefile.Read(path, maxSize)
	if err != nil {
		return config.Config{}, err
	}
	var c config.Config
	if json.Unmarshal(data, &c) != nil || c.Validate() != nil {
		return config.Config{}, ErrInvalid
	}
	canonical, err := json.Marshal(c)
	if err != nil || !bytes.Equal(data, canonical) {
		return config.Config{}, ErrInvalid
	}
	return c, nil
}
