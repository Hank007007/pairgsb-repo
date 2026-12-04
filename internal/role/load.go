// Package role loads the role table and expands role configuration into the
// values carried by a user certificate.
package role

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

// Role is a single entry from config/roles.json.
type Role struct {
	PrincipalTemplates  []string `json:"principal_templates"`
	AllowedHosts        []string `json:"allowed_hosts"`
	MaxTTL              string   `json:"max_ttl"`
	AllowPTY            bool     `json:"allow_pty"`
	DefaultForceCommand string   `json:"default_force_command"`
	SourceCIDRs         []string `json:"source_cidrs"`
}

// MaxTTLDuration parses the role's maximum certificate lifetime.
func (r Role) MaxTTLDuration() (time.Duration, error) {
	if strings.TrimSpace(r.MaxTTL) == "" {
		return 0, fmt.Errorf("role: max_ttl is empty")
	}
	d, err := time.ParseDuration(r.MaxTTL)
	if err != nil {
		return 0, fmt.Errorf("role: max_ttl %q: %w", r.MaxTTL, err)
	}
	if d <= 0 {
		return 0, fmt.Errorf("role: max_ttl %q is not positive", r.MaxTTL)
	}
	return d, nil
}

// Table is the loaded role configuration together with its revision number.
type Table struct {
	mu      sync.RWMutex
	version int
	roles   map[string]Role
}

type roleFile struct {
	Version int             `json:"version"`
	Roles   map[string]Role `json:"roles"`
}

// NewTable builds a table from an in-memory role map. The initial version is 1.
func NewTable(roles map[string]Role) *Table {
	cp := make(map[string]Role, len(roles))
	for name, r := range roles {
		cp[name] = cloneRole(r)
	}
	return &Table{version: 1, roles: cp}
}

// Load reads the role table from path.
func Load(path string) (*Table, error) {
	roles, err := readRoles(path)
	if err != nil {
		return nil, err
	}
	return &Table{version: 1, roles: roles}, nil
}

// Reload replaces the table contents and advances the revision number.
func (t *Table) Reload(path string) error {
	roles, err := readRoles(path)
	if err != nil {
		return err
	}
	t.mu.Lock()
	t.roles = roles
	t.version++
	t.mu.Unlock()
	return nil
}

// Version reports the current revision of the table.
func (t *Table) Version() int {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return t.version
}

// Get returns a named role.
func (t *Table) Get(name string) (Role, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	r, ok := t.roles[name]
	return cloneRole(r), ok
}

// Names returns the role names in sorted order.
func (t *Table) Names() []string {
	t.mu.RLock()
	defer t.mu.RUnlock()
	names := make([]string, 0, len(t.roles))
	for name := range t.roles {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// RoleForPrincipals resolves the role indicated by the group-derived
// principal of a certificate. Templates that contain no {group} placeholder
// do not identify a role.
func (t *Table) RoleForPrincipals(principals []string) (string, Role, bool) {
	t.mu.RLock()
	defer t.mu.RUnlock()
	names := make([]string, 0, len(t.roles))
	for name := range t.roles {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		r := t.roles[name]
		if principalsMatchRole(principals, r) {
			return name, cloneRole(r), true
		}
	}
	return "", Role{}, false
}

func principalsMatchRole(principals []string, r Role) bool {
	for _, tpl := range r.PrincipalTemplates {
		if !strings.Contains(tpl, "{group}") {
			continue
		}
		prefix, suffix, _ := strings.Cut(tpl, "{group}")
		prefix = strings.ReplaceAll(prefix, "{user}", "")
		for _, p := range principals {
			if p == "" || len(p) <= len(prefix)+len(suffix) {
				continue
			}
			if strings.HasPrefix(p, prefix) && strings.HasSuffix(p, suffix) {
				return true
			}
		}
	}
	return false
}

func readRoles(path string) (map[string]Role, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("role: read %s: %w", path, err)
	}
	var f roleFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("role: parse %s: %w", path, err)
	}
	if len(f.Roles) == 0 {
		return nil, fmt.Errorf("role: %s defines no roles", path)
	}
	out := make(map[string]Role, len(f.Roles))
	for name, r := range f.Roles {
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("role: empty role name in %s", path)
		}
		if _, err := r.MaxTTLDuration(); err != nil {
			return nil, fmt.Errorf("role: %s: %w", name, err)
		}
		if len(r.PrincipalTemplates) == 0 {
			return nil, fmt.Errorf("role: %s has no principal templates", name)
		}
		out[name] = cloneRole(r)
	}
	return out, nil
}

func cloneRole(r Role) Role {
	return Role{
		PrincipalTemplates:  append([]string(nil), r.PrincipalTemplates...),
		AllowedHosts:        append([]string(nil), r.AllowedHosts...),
		MaxTTL:              r.MaxTTL,
		AllowPTY:            r.AllowPTY,
		DefaultForceCommand: r.DefaultForceCommand,
		SourceCIDRs:         append([]string(nil), r.SourceCIDRs...),
	}
}
