// Package policy loads authorization rules from disk and matches them against
// a normalized request path.
package policy

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// Rule is one authorization entry as written in a policy file.
type Rule struct {
	ID     string   `json:"id,omitempty"`
	Method string   `json:"method"`
	Path   string   `json:"path"`
	Roles  []string `json:"roles,omitempty"`
	Effect string   `json:"effect"`
}

// CompiledRule is a Rule with its path pattern prepared for matching.
type CompiledRule struct {
	Rule
	pattern string
}

// Snapshot is an immutable view of the rules at one policy version.
type Snapshot struct {
	Rules   []CompiledRule
	Version uint64
}

// Store holds the active policy snapshot and reloads it from disk.
type Store struct {
	mu           sync.RWMutex
	dir          string
	version      uint64
	snap         atomic.Pointer[Snapshot]
	fingerprints map[string]string
}

// LoadDir reads every *.json file under dir and returns a Store at version 1.
func LoadDir(dir string) (*Store, error) {
	rules, fingerprints, err := readDir(dir)
	if err != nil {
		return nil, err
	}
	s := &Store{dir: dir, version: 1, fingerprints: fingerprints}
	s.snap.Store(&Snapshot{Rules: rules, Version: s.version})
	return s, nil
}

// NewStore returns a Store backed directly by rules, without a directory.
func NewStore(rules []Rule) (*Store, error) {
	compiled, err := compileRules(rules)
	if err != nil {
		return nil, err
	}
	s := &Store{version: 1}
	s.snap.Store(&Snapshot{Rules: compiled, Version: s.version})
	return s, nil
}

// Version returns the policy version currently in effect.
func (s *Store) Version() uint64 {
	snap := s.snap.Load()
	if snap == nil {
		return 0
	}
	return snap.Version
}

// Snapshot returns the active immutable snapshot.
func (s *Store) Snapshot() *Snapshot {
	if snap := s.snap.Load(); snap != nil {
		return snap
	}
	return &Snapshot{}
}

// Reload rereads the policy directory. On success the active version is
// advanced and the new snapshot becomes visible atomically. On failure the
// previously active snapshot stays in place.
func (s *Store) Reload() error {
	if s.dir == "" {
		return errors.New("policy: store has no directory")
	}
	rules, fingerprints, err := readDir(s.dir)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.version++
	s.fingerprints = fingerprints
	s.snap.Store(&Snapshot{Rules: rules, Version: s.version})
	return nil
}

// Watch polls dir for changes and reloads the store when the contents change.
// It returns when ctx is done.
func (s *Store) Watch(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 2 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			current, err := fingerprintDir(s.dir)
			if err != nil {
				continue
			}
			s.mu.RLock()
			changed := !sameFingerprints(s.fingerprints, current)
			s.mu.RUnlock()
			if changed {
				_ = s.Reload()
			}
		}
	}
}

// Fingerprint returns a stable digest of the policy directory content.
func (s *Store) Fingerprint() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return fingerprintString(s.fingerprints)
}

func compileRules(rules []Rule) ([]CompiledRule, error) {
	out := make([]CompiledRule, 0, len(rules))
	for i, r := range rules {
		if r.Method == "" {
			return nil, fmt.Errorf("policy: rule %d has no method", i)
		}
		if r.Path == "" || !strings.HasPrefix(r.Path, "/") {
			return nil, fmt.Errorf("policy: rule %d path must start with /", i)
		}
		switch r.Effect {
		case "allow", "deny":
		default:
			return nil, fmt.Errorf("policy: rule %d has invalid effect %q", i, r.Effect)
		}
		out = append(out, CompiledRule{Rule: r, pattern: r.Path})
	}
	return out, nil
}

type policyFile struct {
	Rules []Rule `json:"rules"`
}

func readDir(dir string) ([]CompiledRule, map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)

	fingerprints := make(map[string]string, len(names))
	var all []Rule
	for _, name := range names {
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, nil, err
		}
		sum := sha256.Sum256(data)
		fingerprints[name] = hex.EncodeToString(sum[:])

		rules, err := parseFile(data)
		if err != nil {
			return nil, nil, fmt.Errorf("policy: %s: %w", name, err)
		}
		all = append(all, rules...)
	}
	compiled, err := compileRules(all)
	if err != nil {
		return nil, nil, err
	}
	return compiled, fingerprints, nil
}

func parseFile(data []byte) ([]Rule, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, nil
	}
	if trimmed[0] == '[' {
		var rules []Rule
		if err := json.Unmarshal(trimmed, &rules); err != nil {
			return nil, err
		}
		return rules, nil
	}
	var f policyFile
	if err := json.Unmarshal(trimmed, &f); err != nil {
		return nil, err
	}
	return f.Rules, nil
}

func fingerprintDir(dir string) (map[string]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(data)
		out[e.Name()] = hex.EncodeToString(sum[:])
	}
	return out, nil
}

func sameFingerprints(a, b map[string]string) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

func fingerprintString(m map[string]string) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(k)
		b.WriteByte('=')
		b.WriteString(m[k])
		b.WriteByte('\n')
	}
	sum := sha256.Sum256([]byte(b.String()))
	return hex.EncodeToString(sum[:])
}
