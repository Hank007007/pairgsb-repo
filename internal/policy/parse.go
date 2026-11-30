package policy

import (
	"bytes"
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

// oneOrMany accepts either a scalar or a sequence of scalars. Present
// distinguishes an omitted field from an explicitly empty list.
type oneOrMany struct {
	values  []string
	present bool
}

func (o *oneOrMany) UnmarshalYAML(node *yaml.Node) error {
	switch node.Kind {
	case yaml.ScalarNode:
		var s string
		if err := node.Decode(&s); err != nil {
			return err
		}
		o.values = []string{s}
		o.present = true
		return nil
	case yaml.SequenceNode:
		var list []string
		if err := node.Decode(&list); err != nil {
			return err
		}
		o.values = list
		o.present = true
		return nil
	default:
		return fmt.Errorf("line %d: expected scalar or sequence", node.Line)
	}
}

var resourceLessActions = map[string]struct{}{
	"s3:listallmybuckets":                {},
	"sts:getcalleridentity":              {},
	"sts:getsessiontoken":                {},
	"sts:getfederationtoken":             {},
	"iam:listaccountaliases":             {},
	"iam:listusers":                      {},
	"iam:listroles":                      {},
	"iam:listgroups":                     {},
	"iam:listpolicies":                   {},
	"iam:getaccountsummary":              {},
	"ec2:describeregions":                {},
	"ec2:describeavailabilityzones":      {},
	"organizations:describeorganization": {},
}

func isResourceLessAction(action string) bool {
	a := NormalizeAction(action)
	if strings.ContainsAny(a, "*?") {
		return false
	}
	_, ok := resourceLessActions[a]
	return ok
}

// LoadPolicy parses one policy document. id names the policy and is used in
// statement identifiers returned by the evaluator.
func LoadPolicy(id string, data []byte) (*Policy, error) {
	raws, err := decodePolicies(data)
	if err != nil {
		return nil, fmt.Errorf("policy %q: %w", id, err)
	}

	p := &Policy{ID: id}
	index := 0
	for _, raw := range raws {
		if raw.Version != "" {
			if raw.Version != "2012-10-17" && raw.Version != "2008-10-17" {
				return nil, fmt.Errorf("policy %q: unsupported Version %q", id, raw.Version)
			}
			if p.Version == "" {
				p.Version = raw.Version
			}
		}
		for _, rs := range raw.Statement {
			st, err := buildStatement(index, rs)
			if err != nil {
				return nil, fmt.Errorf("policy %q statement %d: %w", id, index, err)
			}
			p.Statements = append(p.Statements, st)
			index++
		}
	}
	return p, nil
}

// decodePolicies accepts either a single policy mapping or the documented
// top-level array of policy mappings.
func decodePolicies(data []byte) ([]rawPolicy, error) {
	var single rawPolicy
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&single); err == nil {
		return []rawPolicy{single}, nil
	} else {
		var many []rawPolicy
		decMany := yaml.NewDecoder(bytes.NewReader(data))
		decMany.KnownFields(true)
		if errMany := decMany.Decode(&many); errMany == nil {
			return many, nil
		}
		return nil, err
	}
}

func buildStatement(index int, rs rawStatement) (Statement, error) {
	if rs.Effect != string(Allow) && rs.Effect != string(Deny) {
		return Statement{}, fmt.Errorf("invalid or missing Effect %q", rs.Effect)
	}

	hasAction := rs.Action.present
	hasNotAction := rs.NotAction.present
	switch {
	case hasAction && hasNotAction:
		return Statement{}, fmt.Errorf("Action and NotAction may not both be present")
	case !hasAction && !hasNotAction:
		return Statement{}, fmt.Errorf("one of Action or NotAction is required")
	case hasAction && len(rs.Action.values) == 0:
		return Statement{}, fmt.Errorf("Action must not be empty")
	case hasNotAction && len(rs.NotAction.values) == 0:
		return Statement{}, fmt.Errorf("NotAction must not be empty")
	}

	if rs.Resource.present && rs.NotResource.present {
		return Statement{}, fmt.Errorf("Resource and NotResource may not both be present")
	}
	if rs.Resource.present && len(rs.Resource.values) == 0 {
		return Statement{}, fmt.Errorf("Resource must not be empty")
	}
	if rs.NotResource.present && len(rs.NotResource.values) == 0 {
		return Statement{}, fmt.Errorf("NotResource must not be empty")
	}
	for _, resource := range rs.Resource.values {
		if strings.TrimSpace(resource) == "" {
			return Statement{}, fmt.Errorf("Resource must not contain an empty value")
		}
	}
	for _, resource := range rs.NotResource.values {
		if strings.TrimSpace(resource) == "" {
			return Statement{}, fmt.Errorf("NotResource must not contain an empty value")
		}
	}

	for _, action := range rs.Action.values {
		if strings.TrimSpace(action) == "" {
			return Statement{}, fmt.Errorf("Action must not contain an empty value")
		}
	}
	for _, action := range rs.NotAction.values {
		if strings.TrimSpace(action) == "" {
			return Statement{}, fmt.Errorf("NotAction must not contain an empty value")
		}
	}

	st := Statement{
		Index:        index,
		ID:           rs.Sid,
		Effect:       Effect(rs.Effect),
		Actions:      append([]string(nil), rs.Action.values...),
		NotActions:   append([]string(nil), rs.NotAction.values...),
		Resources:    append([]string(nil), rs.Resource.values...),
		NotResources: append([]string(nil), rs.NotResource.values...),
	}

	if !rs.Resource.present && !rs.NotResource.present {
		if hasNotAction {
			return Statement{}, fmt.Errorf("Resource is required with NotAction")
		}
		for _, action := range st.Actions {
			if !isResourceLessAction(action) {
				return Statement{}, fmt.Errorf("Resource is required for action %q", action)
			}
		}
		st.Resources = []string{"*"}
	}

	if st.ID == "" {
		st.ID = fmt.Sprintf("#%d", index)
	}

	if len(rs.Condition) > 0 {
		st.Condition = make(ConditionBlock, len(rs.Condition))
		for op, entries := range rs.Condition {
			if err := validateConditionOperator(op); err != nil {
				return Statement{}, err
			}
			keys := make(map[string][]string, len(entries))
			for key, vals := range entries {
				keys[key] = append([]string(nil), vals.values...)
			}
			st.Condition[op] = keys
		}
	}

	return st, nil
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
