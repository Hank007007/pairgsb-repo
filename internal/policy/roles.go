// Package policy loads role policy documents. See docs/lease-design.md §3.
package policy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// Role is the effective, validated policy for one database role.
type Role struct {
	Name                 string
	Backend              string
	AllowedWorkloads     []string
	MaxTTL               time.Duration
	AllowRenew           bool
	MaxLeasesPerIdentity int
	// Revision identifies the policy content this role was loaded from (§3.3).
	Revision string
}

// Snapshot is an immutable view of all roles known at one moment.
type Snapshot struct {
	roles    map[string]*Role
	revision string
	loadedAt time.Time
}

// Revision returns the revision of the snapshot as a whole.
func (s *Snapshot) Revision() string {
	if s == nil {
		return ""
	}
	return s.revision
}

// Role looks up a role by its exact name.
func (s *Snapshot) Role(name string) (*Role, bool) {
	if s == nil {
		return nil, false
	}
	r, ok := s.roles[name]
	return r, ok
}

// Names lists the loaded role names in sorted order.
func (s *Snapshot) Names() []string {
	if s == nil {
		return nil
	}
	names := make([]string, 0, len(s.roles))
	for n := range s.roles {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

type fileDoc struct {
	Revision string               `yaml:"revision"`
	Roles    map[string]*roleFile `yaml:"roles"`
}

type roleFile struct {
	Backend              string   `yaml:"backend"`
	AllowedWorkloads     []string `yaml:"allowed_workloads"`
	MaxTTL               any      `yaml:"max_ttl"`
	AllowRenew           bool     `yaml:"allow_renew"`
	MaxLeasesPerIdentity int      `yaml:"max_leases_per_identity"`
}

// DefaultMaxTTL is the fallback lease ceiling (§3.3).
const DefaultMaxTTL = 24 * time.Hour

// Store holds the currently loaded policy snapshot and supports atomic
// replacement when policy files change.
type Store struct {
	mu   sync.RWMutex
	snap *Snapshot
}

// NewStore returns an empty policy store. Until Load succeeds every role
// lookup misses.
func NewStore() *Store {
	return &Store{snap: &Snapshot{roles: map[string]*Role{}, revision: "", loadedAt: time.Now().UTC()}}
}

// LoadDirectory reads every .yaml/.yml file in dir, validates all of them, and
// swaps in the resulting snapshot when the whole set parsed cleanly.
func (s *Store) LoadDirectory(dir string) error {
	files, err := policyFiles(dir)
	if err != nil {
		return err
	}
	snap, err := LoadFiles(files)
	if err != nil {
		return err
	}
	s.mu.Lock()
	s.snap = snap
	s.mu.Unlock()
	return nil
}

// Set replaces the snapshot directly. Tests and embedders use it.
func (s *Store) Set(snap *Snapshot) {
	s.mu.Lock()
	s.snap = snap
	s.mu.Unlock()
}

// Snapshot returns the current snapshot.
func (s *Store) Snapshot() *Snapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snap
}

func policyFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		if ext == ".yaml" || ext == ".yml" {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	sort.Strings(files)
	if len(files) == 0 {
		return nil, fmt.Errorf("policy: no yaml files in %q", dir)
	}
	return files, nil
}

// LoadFiles parses the given policy files into one snapshot. Any invalid file
// fails the whole load; callers never see a partially applied policy set.
func LoadFiles(files []string) (*Snapshot, error) {
	roles := map[string]*Role{}
	hashes := make([]string, 0, len(files))
	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			return nil, fmt.Errorf("policy: read %s: %w", file, err)
		}
		var doc fileDoc
		if err := yaml.Unmarshal(raw, &doc); err != nil {
			return nil, fmt.Errorf("policy: parse %s: %w", file, err)
		}
		fileRevision := doc.Revision
		if fileRevision == "" {
			sum := sha256.Sum256(raw)
			fileRevision = hex.EncodeToString(sum[:8])
		}
		hashes = append(hashes, fileRevision)
		if len(doc.Roles) == 0 {
			return nil, fmt.Errorf("policy: %s declares no roles", file)
		}
		for name, rf := range doc.Roles {
			if rf == nil {
				return nil, fmt.Errorf("policy: %s role %q is empty", file, name)
			}
			role, err := buildRole(name, fileRevision, rf)
			if err != nil {
				return nil, fmt.Errorf("policy: %s role %q: %w", file, name, err)
			}
			if _, dup := roles[name]; dup {
				return nil, fmt.Errorf("policy: role %q declared more than once", name)
			}
			roles[name] = role
		}
	}
	sort.Strings(hashes)
	return &Snapshot{
		roles:    roles,
		revision: strings.Join(hashes, ","),
		loadedAt: time.Now().UTC(),
	}, nil
}

// NewSnapshot builds a snapshot from explicit roles. Handy for embedders and
// tests that do not read policy files.
func NewSnapshot(roles ...*Role) *Snapshot {
	m := make(map[string]*Role, len(roles))
	revisions := make([]string, 0, len(roles))
	seen := map[string]bool{}
	for _, r := range roles {
		if r == nil {
			continue
		}
		m[r.Name] = r
		if r.Revision != "" && !seen[r.Revision] {
			seen[r.Revision] = true
			revisions = append(revisions, r.Revision)
		}
	}
	sort.Strings(revisions)
	return &Snapshot{
		roles:    m,
		revision: strings.Join(revisions, ","),
		loadedAt: time.Now().UTC(),
	}
}

// ParseRolePolicy is the single-role entry point. It accepts either a document
// with a one-entry `roles:` map or a bare role document, and normalises the
// result the same way a policy file would be.
func ParseRolePolicy(raw []byte) (*Role, error) {
	var doc fileDoc
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("policy: parse: %w", err)
	}
	revision := doc.Revision
	if revision == "" {
		sum := sha256.Sum256(raw)
		revision = hex.EncodeToString(sum[:8])
	}
	if len(doc.Roles) > 0 {
		if len(doc.Roles) != 1 {
			return nil, fmt.Errorf("policy: expected exactly one role, found %d", len(doc.Roles))
		}
		for name, rf := range doc.Roles {
			if rf == nil {
				return nil, fmt.Errorf("policy: role %q is empty", name)
			}
			return buildRole(name, revision, rf)
		}
	}
	// Bare role document: the top-level scalar fields describe one role.
	var bare roleFile
	if err := yaml.Unmarshal(raw, &bare); err != nil {
		return nil, fmt.Errorf("policy: parse: %w", err)
	}
	name := strings.TrimSpace(bareRoleName(raw))
	if name == "" {
		return nil, fmt.Errorf("policy: role name is required")
	}
	return buildRole(name, revision, &bare)
}

// bareRoleName extracts an optional `name:` field from a bare role document.
func bareRoleName(raw []byte) string {
	var probe struct {
		Name string `yaml:"name"`
	}
	if err := yaml.Unmarshal(raw, &probe); err != nil {
		return ""
	}
	return probe.Name
}

// buildRole turns one role document into a Role. max_ttl and
// max_leases_per_identity are normalised here; a missing or malformed max_ttl
// invalidates the role document.
func buildRole(name, revision string, rf *roleFile) (*Role, error) {
	maxTTL, err := ParseTTL(rf.MaxTTL)
	if err != nil {
		return nil, err
	}
	backend := strings.TrimSpace(rf.Backend)
	if backend == "" {
		backend = "primary"
	}
	allowed := make([]string, 0, len(rf.AllowedWorkloads))
	for _, w := range rf.AllowedWorkloads {
		w = strings.TrimSpace(w)
		if w == "" {
			continue
		}
		allowed = append(allowed, w)
	}
	return &Role{
		Name:                 name,
		Backend:              backend,
		AllowedWorkloads:     allowed,
		MaxTTL:               maxTTL,
		AllowRenew:           rf.AllowRenew,
		MaxLeasesPerIdentity: rf.MaxLeasesPerIdentity,
		Revision:             revision,
	}, nil
}

// ParseTTL converts a YAML scalar to a duration (§3.2, §3.3). Scalars are read
// as integer seconds. Missing, non-positive, and malformed values are errors.
func ParseTTL(v any) (time.Duration, error) {
	var ttl time.Duration
	switch t := v.(type) {
	case nil:
		return 0, fmt.Errorf("max_ttl is required")
	case time.Duration:
		ttl = t
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return 0, fmt.Errorf("max_ttl is empty")
		}
		if seconds, err := strconv.ParseInt(s, 10, 64); err == nil {
			if seconds > math.MaxInt64/int64(time.Second) || seconds < math.MinInt64/int64(time.Second) {
				return 0, fmt.Errorf("max_ttl %q overflows time.Duration", s)
			}
			ttl = time.Duration(seconds) * time.Second
		} else {
			parsed, err := time.ParseDuration(s)
			if err != nil {
				return 0, fmt.Errorf("max_ttl %q is not a valid duration: %w", s, err)
			}
			ttl = parsed
		}
	case int:
		if int64(t) > math.MaxInt64/int64(time.Second) || int64(t) < math.MinInt64/int64(time.Second) {
			return 0, fmt.Errorf("max_ttl %d overflows time.Duration", t)
		}
		ttl = time.Duration(t) * time.Second
	case int64:
		if t > math.MaxInt64/int64(time.Second) || t < math.MinInt64/int64(time.Second) {
			return 0, fmt.Errorf("max_ttl %d overflows time.Duration", t)
		}
		ttl = time.Duration(t) * time.Second
	case uint64:
		if t > uint64(math.MaxInt64/int64(time.Second)) {
			return 0, fmt.Errorf("max_ttl %d overflows time.Duration", t)
		}
		ttl = time.Duration(t) * time.Second
	default:
		return 0, fmt.Errorf("max_ttl has unsupported type %T", v)
	}
	if ttl <= 0 {
		return 0, fmt.Errorf("max_ttl must be greater than zero")
	}
	return ttl, nil
}
