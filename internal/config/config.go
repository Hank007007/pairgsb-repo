package config

import (
	"encoding/json"
	"os"
)

// Config is the on-disk scanner configuration.
//
// All fields are optional; zero values fall back to the defaults documented
// in docs/scan-design.md.
type Config struct {
	// Allowlist holds SHA-256 hex digests, optionally prefixed with
	// "detector-id:".
	Allowlist []string `json:"allowlist,omitempty"`
	// Baseline is the path to a baseline file. It is resolved relative to the
	// scan root when not absolute.
	Baseline string `json:"baseline,omitempty"`
	// Entropy tunes the high-entropy rule.
	Entropy Entropy `json:"entropy,omitempty"`
	// Exclude adds path prefixes to skip, on top of the built-in list.
	Exclude []string `json:"exclude,omitempty"`
	// MaxFileBytes is the per-file read cap.
	MaxFileBytes int64 `json:"maxFileBytes,omitempty"`
}

// Entropy mirrors detector.EntropyConfig without importing the detector
// package into the config layer.
type Entropy struct {
	MinLength int      `json:"minLength,omitempty"`
	Threshold float64  `json:"threshold,omitempty"`
	Prefixes  []string `json:"prefixes,omitempty"`
}

// Load reads a configuration file. An empty path or missing file yields an
// empty configuration.
func Load(path string) (*Config, error) {
	cfg := &Config{}
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return cfg, nil
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}
