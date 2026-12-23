package configstore

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/hamedtanha/solowolf/internal/config"
)

func fixture(t *testing.T) (string, config.Config) {
	t.Helper()
	dir := t.TempDir()
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	c := config.Defaults()
	c.Wallet = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	c.Worker = "SoloWolf-LAB"
	c.Pool = config.Pool{Host: "pool.example.com", Port: 3335}
	return filepath.Join(dir, "config.json"), c
}

func TestCreateOnce(t *testing.T) {
	path, c := fixture(t)
	if Create(path, config.Defaults()) == nil {
		t.Fatal("accepted incomplete setup")
	}
	if _, err := Load(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected missing file, got %v", err)
	}
	if err := Create(path, c); err != nil {
		t.Fatal(err)
	}
	other := c
	other.Worker = "second"
	if err := Create(path, other); !errors.Is(err, os.ErrExist) {
		t.Fatalf("expected existing file, got %v", err)
	}
	if got, err := Load(path); err != nil || got != c {
		t.Fatalf("original settings unavailable: %v", err)
	}
}

func TestInvalidFile(t *testing.T) {
	path, c := fixture(t)
	if err := Create(path, c); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]byte{
		[]byte("{}"),
		append([]byte(`{"version":1,`), data[1:]...),
		bytes.Replace(data, []byte(`,"autostart":false`), nil, 1),
		bytes.Replace(data, []byte(c.Wallet), []byte("bad"), 1),
		append(data, '{', '}'),
		make([]byte, maxSize+1),
	} {
		if err := os.WriteFile(path, bad, 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path); err == nil || got != (config.Config{}) {
			t.Fatal("invalid configuration returned")
		}
	}
}

func TestPrivateAccess(t *testing.T) {
	path, c := fixture(t)
	if err := Create(path, c); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(path, path+".link"); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path + ".link"); err == nil {
		t.Fatal("followed symlink")
	}
	fifo := path + ".fifo"
	if err := syscall.Mkfifo(fifo, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(fifo); err == nil {
		t.Fatal("accepted FIFO")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("accepted public file")
	}
}
