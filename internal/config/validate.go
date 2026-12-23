package config

import (
	"errors"
	"net/netip"
	"regexp"
	"strings"
)

var (
	ErrVersion  = errors.New("unsupported configuration version")
	ErrPoolHost = errors.New("invalid pool hostname or IP address")
	ErrPoolPort = errors.New("pool port must be between 1 and 65535")
	ErrWorker   = errors.New("invalid worker name")
	ErrThreads  = errors.New("thread count cannot be negative")
	ErrCPULimit = errors.New("CPU limit must be between 1 and 100 percent")
	ErrNetwork  = errors.New("unsupported network mode")
)

var (
	workerPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)
	hostLabel     = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?$`)
)

func validHost(host string) bool {
	if host == "" || len(host) > 253 {
		return false
	}

	if ip, err := netip.ParseAddr(host); err == nil {
		return ip.Zone() == "" && !ip.IsUnspecified() && !ip.IsMulticast()
	}

	if strings.Trim(host, "0123456789.") == "" {
		return false
	}

	for _, label := range strings.Split(host, ".") {
		if !hostLabel.MatchString(label) {
			return false
		}
	}

	return true
}

func (p Pool) Validate() error {
	if !validHost(p.Host) {
		return ErrPoolHost
	}

	if p.Port < 1 || p.Port > 65535 {
		return ErrPoolPort
	}

	return nil
}

func (c CPU) Validate() error {
	if c.Threads < 0 {
		return ErrThreads
	}

	if c.LimitPercent < 1 || c.LimitPercent > 100 {
		return ErrCPULimit
	}

	return nil
}

// Validate checks a complete configuration before persistence.
func (c Config) Validate() error {
	if c.Version != CurrentVersion {
		return ErrVersion
	}

	if err := ValidateWallet(c.Wallet); err != nil {
		return err
	}

	if err := c.Pool.Validate(); err != nil {
		return err
	}

	if !workerPattern.MatchString(c.Worker) {
		return ErrWorker
	}

	if err := c.CPU.Validate(); err != nil {
		return err
	}

	if c.Network.Mode != Direct {
		return ErrNetwork
	}

	return nil
}
