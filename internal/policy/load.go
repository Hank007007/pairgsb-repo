package policy

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
)

// Effect is the outcome a rule asks for.
type Effect string

const (
	Allow Effect = "allow"
	Deny  Effect = "deny"
)

// Rule is one policy entry. A zero condition is absent and does not constrain
// the rule.
type Rule struct {
	ID       string   `json:"id"`
	Action   string   `json:"action"`
	Allow    bool     `json:"allow"`
	Priority int      `json:"priority"`
	Uid      *uint32  `json:"uid,omitempty"`
	Gid      *uint32  `json:"gid,omitempty"`
	Groups   []uint32 `json:"groups,omitempty"`
	Exe      string   `json:"exe,omitempty"`
	Cgroup   string   `json:"cgroup,omitempty"`
}

// Effect reports whether the rule grants or refuses the action.
func (r Rule) Effect() Effect {
	if r.Allow {
		return Allow
	}
	return Deny
}

// Conditions reports how many subject conditions the rule declares.
func (r Rule) Conditions() int {
	n := 0
	if r.Uid != nil {
		n++
	}
	if r.Gid != nil {
		n++
	}
	if len(r.Groups) > 0 {
		n++
	}
	if r.Exe != "" {
		n++
	}
	if r.Cgroup != "" {
		n++
	}
	return n
}

// Policy is a validated rule set plus the default effect.
type Policy struct {
	Version    uint64 `json:"-"`
	Default    Effect `json:"default"`
	DefaultRaw string `json:"-"`
	Rules      []Rule `json:"rules"`
}

type rawPolicy struct {
	Default json.RawMessage `json:"default"`
	Rules   []Rule          `json:"rules"`
}

// LoadFile reads and validates a policy document.
func LoadFile(path string) (*Policy, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// Parse decodes a policy document and checks its structure. The returned
// policy's rules keep file order; ordering is decided at evaluation time.
func Parse(data []byte) (*Policy, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()

	var raw rawPolicy
	if err := dec.Decode(&raw); err != nil {
		return nil, fmt.Errorf("policy: decode: %w", err)
	}
	if err := trailing(dec); err != nil {
		return nil, err
	}

	def, err := parseEffect(raw.Default)
	if err != nil {
		return nil, err
	}

	seen := make(map[string]bool, len(raw.Rules))
	rules := make([]Rule, 0, len(raw.Rules))
	for i, r := range raw.Rules {
		if strings.TrimSpace(r.Action) == "" {
			return nil, fmt.Errorf("policy: rule %d: missing action", i)
		}
		if r.ID == "" {
			r.ID = fmt.Sprintf("rule-%d", i)
		}
		if seen[r.ID] {
			return nil, fmt.Errorf("policy: duplicate rule id %q", r.ID)
		}
		seen[r.ID] = true
		if r.Exe != "" && !strings.HasPrefix(r.Exe, "/") {
			return nil, fmt.Errorf("policy: rule %q: exe must be absolute", r.ID)
		}
		if r.Cgroup != "" && !strings.HasPrefix(r.Cgroup, "/") {
			return nil, fmt.Errorf("policy: rule %q: cgroup must be absolute", r.ID)
		}
		rules = append(rules, r)
	}

	return &Policy{
		Default:    def,
		DefaultRaw: string(raw.Default),
		Rules:      rules,
	}, nil
}

func parseEffect(raw json.RawMessage) (Effect, error) {
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", fmt.Errorf("policy: default must be a string: %w", err)
	}
	switch Effect(strings.ToLower(s)) {
	case Allow:
		return Allow, nil
	case Deny:
		return Deny, nil
	default:
		return "", fmt.Errorf("policy: unknown default %q", s)
	}
}

func trailing(dec *json.Decoder) error {
	var extra json.RawMessage
	err := dec.Decode(&extra)
	if err == io.EOF {
		return nil
	}
	if err != nil {
		return fmt.Errorf("policy: trailing data: %w", err)
	}
	return errors.New("policy: trailing data after document")
}

// RulesFor returns the rules that name action, in file order. The caller is
// responsible for ranking them.
func (p *Policy) RulesFor(action string) []Rule {
	if p == nil {
		return nil
	}
	out := make([]Rule, 0, 4)
	for _, r := range p.Rules {
		if r.Action == action {
			out = append(out, r)
		}
	}
	return out
}

// Actions lists the distinct actions named by the policy, sorted.
func (p *Policy) Actions() []string {
	if p == nil {
		return nil
	}
	set := make(map[string]struct{}, len(p.Rules))
	for _, r := range p.Rules {
		set[r.Action] = struct{}{}
	}
	out := make([]string, 0, len(set))
	for a := range set {
		out = append(out, a)
	}
	sort.Strings(out)
	return out
}

// RuleByID returns the rule with the given identifier.
func (p *Policy) RuleByID(id string) (Rule, bool) {
	if p == nil {
		return Rule{}, false
	}
	for _, r := range p.Rules {
		if r.ID == id {
			return r, true
		}
	}
	return Rule{}, false
}
