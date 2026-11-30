package policy

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v3"
)

// rawPolicy mirrors the YAML shape of a policy document.
type rawPolicy struct {
	Version   string         `yaml:"Version"`
	ID        string         `yaml:"Id"`
	Statement []rawStatement `yaml:"Statement"`
}

type rawStatement struct {
	Sid         string                          `yaml:"Sid"`
	Effect      string                          `yaml:"Effect"`
	Action      oneOrMany                       `yaml:"Action"`
	NotAction   oneOrMany                       `yaml:"NotAction"`
	Resource    oneOrMany                       `yaml:"Resource"`
	NotResource oneOrMany                       `yaml:"NotResource"`
	Condition   map[string]map[string]oneOrMany `yaml:"Condition"`
}

// oneOrMany accepts either a scalar or a sequence of scalars.
type oneOrMany []string

func (o *oneOrMany) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		var s string
		if err := node.Decode(&s); err != nil {
			return err
		}
		*o = []string{s}
		return nil
	case yaml.SequenceNode:
		var list []string
		if err := node.Decode(&list); err != nil {
			return err
		}
		*o = list
		return nil
	default:
		return fmt.Errorf("line %d: expected scalar or sequence", node.Line)
	}
}

// LoadPolicy parses one policy document. id names the policy and is used in
// statement identifiers returned by the evaluator.
func LoadPolicy(id string, data []byte) (*Policy, error) {
	var raw rawPolicy
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("policy %q: %w", id, err)
	}

	p := &Policy{ID: id, Version: raw.Version}
	for i, rs := range raw.Statement {
		st := Statement{
			Index:        i,
			ID:           rs.Sid,
			Actions:      append([]string(nil), rs.Action...),
			NotActions:   append([]string(nil), rs.NotAction...),
			Resources:    append([]string(nil), rs.Resource...),
			NotResources: append([]string(nil), rs.NotResource...),
		}

		st.Effect = Allow
		if Effect(rs.Effect) == Deny {
			st.Effect = Deny
		}

		if len(st.Actions) == 0 {
			st.Actions = []string{"*"}
		}
		if len(st.Resources) == 0 {
			st.Resources = []string{"*"}
		}

		if st.ID == "" {
			st.ID = fmt.Sprintf("#%d", i)
		}

		if len(rs.Condition) > 0 {
			st.Condition = make(ConditionBlock, len(rs.Condition))
			for op, entries := range rs.Condition {
				keys := make(map[string][]string, len(entries))
				for key, vals := range entries {
					keys[key] = append([]string(nil), vals...)
				}
				st.Condition[op] = keys
			}
		}

		p.Statements = append(p.Statements, st)
	}
	return p, nil
}

// StatementID returns the identifier used for a statement that matched.
func (p *Policy) StatementID(st Statement) string {
	sid := st.ID
	if sid == "" {
		sid = fmt.Sprintf("#%d", st.Index)
	}
	return p.ID + ":" + sid
}

// NormalizeAction lower-cases an action name for case-insensitive
// comparison.
func NormalizeAction(a string) string {
	return strings.ToLower(strings.TrimSpace(a))
}
