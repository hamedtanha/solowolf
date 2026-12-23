package config

import (
	"encoding/json"
	"testing"
)

func TestDefaults(t *testing.T) {
	c := Defaults()

	if c.Version != CurrentVersion {
		t.Fatal("unexpected configuration version")
	}

	if c.Wallet != "" {
		t.Fatal("wallet must require user input")
	}

	if c.Pool != (Pool{}) {
		t.Fatal("pool must require user selection")
	}

	if c.Worker != "" {
		t.Fatal("worker must be supplied by setup")
	}

	if c.CPU.Threads != 0 {
		t.Fatal("automatic thread selection expected")
	}

	if c.CPU.LimitPercent != 95 {
		t.Fatal("unexpected CPU ceiling")
	}

	if c.Network.Mode != Direct {
		t.Fatal("direct network must be the default")
	}

	if c.Autostart {
		t.Fatal("autostart requires explicit consent")
	}
}

func TestIndependentDefaults(t *testing.T) {
	a := Defaults()
	b := Defaults()

	a.CPU.Threads = 2
	a.Autostart = true
	a.Worker = "lab"

	if b != Defaults() {
		t.Fatal("default configuration was modified")
	}
}

func TestConfigJSONRoundTrip(t *testing.T) {
	original := Defaults()

	original.Pool = Pool{
		Host: "pool.example.com",
		Port: 3333,
	}

	original.Worker = "lab"
	original.CPU.Threads = 3

	data, err := json.Marshal(original)
	if err != nil {
		t.Fatal(err)
	}

	var restored Config
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}

	if restored != original {
		t.Fatal("configuration changed during JSON round trip")
	}
}
