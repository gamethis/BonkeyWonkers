// Package config loads and validates the watchdog's runtime configuration
// from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"time"
)

// Environment variables read by FromEnv.
const (
	EnvListenAddr = "BONKEY_LISTEN_ADDR" // optional, default DefaultListenAddr
	EnvPolicyPath = "BONKEY_POLICY_PATH" // required
	EnvPolicyTTL  = "BONKEY_POLICY_TTL"  // optional Go duration, default DefaultPolicyTTL
)

// Defaults applied when the optional variables are unset.
const (
	DefaultListenAddr = "127.0.0.1:8181"
	DefaultPolicyTTL  = 2 * time.Second
)

// Config is the watchdog's runtime configuration.
type Config struct {
	ListenAddr string
	PolicyPath string
	PolicyTTL  time.Duration
}

// FromEnv builds a Config from the process environment and validates it.
func FromEnv() (Config, error) {
	return parse(os.Getenv)
}

// parse builds a Config using getenv, so tests can supply their own values.
func parse(getenv func(string) string) (Config, error) {
	cfg := Config{
		ListenAddr: getenv(EnvListenAddr),
		PolicyPath: getenv("BONKEY_POLICY_FILE"),
		PolicyTTL:  DefaultPolicyTTL,
	}
	if cfg.ListenAddr == "" {
		cfg.ListenAddr = DefaultListenAddr
	}
	if raw := getenv(EnvPolicyTTL); raw != "" {
		ttl, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("%s: %w", EnvPolicyTTL, err)
		}
		cfg.PolicyTTL = ttl
	}
	return cfg, cfg.Validate()
}

// Validate reports whether the configuration is usable.
func (c Config) Validate() error {
	if c.PolicyPath == "" {
		return errors.New("policy path is required (set " + EnvPolicyPath + ")")
	}
	if c.PolicyTTL <= 0 {
		return fmt.Errorf("policy TTL must be positive, got %v", c.PolicyTTL)
	}
	return nil
}
