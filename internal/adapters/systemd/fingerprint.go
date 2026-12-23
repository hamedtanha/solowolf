package systemd

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

const maxConfigSize = 1024 * 1024
const maxConfigFiles = 128

func writeField(h hash.Hash, data []byte) {
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], uint64(len(data)))
	h.Write(size[:])
	h.Write(data)
}

// Fingerprint hashes the fragment and ordered drop-ins.
// It does not modify or reload systemd configuration.
func Fingerprint(fragment string, dropIns []string) (string, error) {
	if len(dropIns) >= maxConfigFiles {
		return "", fmt.Errorf("too many configuration files")
	}

	paths := append([]string{fragment}, dropIns...)
	seen := make(map[string]bool)
	h := sha256.New()

	writeField(h, []byte("solowolf-systemd-config-v1"))

	for _, path := range paths {
		if !filepath.IsAbs(path) ||
			filepath.Clean(path) != path ||
			seen[path] {
			return "", fmt.Errorf("invalid configuration path")
		}

		seen[path] = true

		data, err := readConfig(path)
		if err != nil {
			return "", err
		}

		writeField(h, []byte(path))
		writeField(h, data)
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}

func readConfig(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() ||
		info.Size() > maxConfigSize {
		return nil, fmt.Errorf("invalid configuration file")
	}

	// Avoid following a substituted symlink or blocking on a substituted FIFO.
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	opened, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !opened.Mode().IsRegular() || opened.Size() > maxConfigSize || !os.SameFile(info, opened) {
		return nil, fmt.Errorf("configuration file changed or is invalid")
	}

	data, err := io.ReadAll(io.LimitReader(f, maxConfigSize+1))
	if err != nil {
		return nil, err
	}

	if len(data) > maxConfigSize {
		return nil, fmt.Errorf("configuration file too large")
	}

	return data, nil
}
