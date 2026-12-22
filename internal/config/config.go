// Package config defines SoloWolf's local configuration.
package config

const CurrentVersion = 1

type NetworkMode string

const (
	Direct NetworkMode = "direct"
)

type Config struct {
	Version   int     `json:"version"`
	Wallet    string  `json:"wallet"`
	Pool      Pool    `json:"pool"`
	Worker    string  `json:"worker"`
	CPU       CPU     `json:"cpu"`
	Network   Network `json:"network"`
	Autostart bool    `json:"autostart"`
}

type Pool struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type CPU struct {
	// Zero requests automatic thread selection.
	Threads      int `json:"threads"`
	LimitPercent int `json:"limit_percent"`
}

type Network struct {
	Mode NetworkMode `json:"mode"`
}

// Defaults returns an incomplete configuration for first setup.
// It never authorizes mining.
func Defaults() Config {
	return Config{
		Version: CurrentVersion,
		CPU: CPU{
			Threads:      0,
			LimitPercent: 95,
		},
		Network: Network{
			Mode: Direct,
		},
		Autostart: false,
	}
}
