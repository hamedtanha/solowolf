package config

import (
	"errors"
	"strings"
	"testing"
)

func validConfig() Config {
	c := Defaults()
	c.Wallet = "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	c.Worker = "SoloWolf-LAB"
	c.Pool = Pool{Host: "stratum.sololuck.io", Port: 3335}
	return c
}

func TestConfigValidation(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*Config)
		want   error
	}{
		{"valid", func(c *Config) {}, nil},
		{"version", func(c *Config) { c.Version = 99 }, ErrVersion},
		{"wallet", func(c *Config) { c.Wallet = "" }, ErrWalletRequired},
		{"empty host", func(c *Config) { c.Pool.Host = "" }, ErrPoolHost},
		{"url", func(c *Config) { c.Pool.Host = "https://pool.example" }, ErrPoolHost},
		{"invalid IP", func(c *Config) { c.Pool.Host = "999.1.1.1" }, ErrPoolHost},
		{"IPv4", func(c *Config) { c.Pool.Host = "192.0.2.1" }, nil},
		{"IPv6", func(c *Config) { c.Pool.Host = "2001:db8::1" }, nil},
		{"port zero", func(c *Config) { c.Pool.Port = 0 }, ErrPoolPort},
		{"port overflow", func(c *Config) { c.Pool.Port = 65536 }, ErrPoolPort},
		{"worker empty", func(c *Config) { c.Worker = "" }, ErrWorker},
		{"worker spaces", func(c *Config) { c.Worker = "bad worker" }, ErrWorker},
		{"worker long", func(c *Config) { c.Worker = strings.Repeat("a", 65) }, ErrWorker},
		{"negative threads", func(c *Config) { c.CPU.Threads = -1 }, ErrThreads},
		{"auto threads", func(c *Config) { c.CPU.Threads = 0 }, nil},
		{"manual threads", func(c *Config) { c.CPU.Threads = 3 }, nil},
		{"CPU zero", func(c *Config) { c.CPU.LimitPercent = 0 }, ErrCPULimit},
		{"CPU overflow", func(c *Config) { c.CPU.LimitPercent = 101 }, ErrCPULimit},
		{"CPU maximum", func(c *Config) { c.CPU.LimitPercent = 100 }, nil},
		{"network", func(c *Config) { c.Network.Mode = "invalid" }, ErrNetwork},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := validConfig()
			tt.modify(&c)

			if err := c.Validate(); !errors.Is(err, tt.want) {
				t.Fatalf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestDefaultsRequireSetup(t *testing.T) {
	if err := Defaults().Validate(); !errors.Is(err, ErrWalletRequired) {
		t.Fatalf("unexpected result: %v", err)
	}
}
