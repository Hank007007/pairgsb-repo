package bus

import (
	"fmt"
	"os"
	"strings"
)

// Config is the control-plane view of intake limits.
//
// It mirrors the YAML shape:
//
//	intake:
//	  max_depth: 8
//	  max_nodes: 4096
//	  max_body_bytes: 65536
//	  dedup_window: 1024
//	  hmac_secret_env: TAGLOOM_SECRET
type Config struct {
	Intake IntakeConfig `yaml:"intake"`
}

// IntakeConfig carries the per-envelope ceilings and the dedup window size.
type IntakeConfig struct {
	MaxDepth      int    `yaml:"max_depth"`
	MaxNodes      int    `yaml:"max_nodes"`
	MaxBodyBytes  int    `yaml:"max_body_bytes"`
	DedupWindow   int    `yaml:"dedup_window"`
	HMACSecretEnv string `yaml:"hmac_secret_env"`
}

// Options converts the control-plane config into runtime options.
func (c IntakeConfig) Options() Options {
	return Options{
		MaxDepth:     c.MaxDepth,
		MaxNodes:     c.MaxNodes,
		MaxBodyBytes: c.MaxBodyBytes,
		DedupWindow:  c.DedupWindow,
	}
}

// Secret resolves the HMAC secret from the configured environment variable.
func (c IntakeConfig) Secret() []byte {
	name := strings.TrimSpace(c.HMACSecretEnv)
	if name == "" {
		return nil
	}
	return []byte(os.Getenv(name))
}

// ParseConfig reads the documented YAML subset: one top-level intake mapping
// of scalar keys.
func ParseConfig(data []byte) (Config, error) {
	var cfg Config
	section := ""
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if !strings.HasPrefix(line, " ") && !strings.HasPrefix(line, "\t") {
			name, rest, ok := strings.Cut(trimmed, ":")
			if !ok {
				return cfg, fmt.Errorf("bus: malformed config line %q", line)
			}
			if strings.TrimSpace(rest) != "" {
				return cfg, fmt.Errorf("bus: unsupported inline value in %q", line)
			}
			section = strings.TrimSpace(name)
			continue
		}
		if section != "intake" {
			continue
		}
		key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if !ok {
			return cfg, fmt.Errorf("bus: malformed config line %q", line)
		}
		value = strings.TrimSpace(value)
		value = strings.Trim(value, `"'`)
		switch strings.TrimSpace(key) {
		case "max_depth":
			cfg.Intake.MaxDepth = parsePositive(value)
		case "max_nodes":
			cfg.Intake.MaxNodes = parsePositive(value)
		case "max_body_bytes":
			cfg.Intake.MaxBodyBytes = parsePositive(value)
		case "dedup_window":
			cfg.Intake.DedupWindow = parsePositive(value)
		case "hmac_secret_env":
			cfg.Intake.HMACSecretEnv = value
		}
	}
	return cfg, nil
}

// parsePositive parses a decimal integer, treating an empty or non-positive
// value as "not configured".
func parsePositive(s string) int {
	n := 0
	negative := false
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i == 0 && (c == '+' || c == '-') {
			negative = c == '-'
			continue
		}
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	if negative || n <= 0 {
		return 0
	}
	return n
}
