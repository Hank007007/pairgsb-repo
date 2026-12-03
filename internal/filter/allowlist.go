package filter

import "fmt"

// Policy is the per-tenant operator policy handed to the gateway.
type Policy struct {
	// Strict selects the restricted operator set for tenants that opt in.
	Strict bool
}

// OperatorError reports an operator that the policy does not permit.
type OperatorError struct {
	Operator string
	Path     string
}

func (e *OperatorError) Error() string {
	return fmt.Sprintf("filter: operator %q is not permitted (at %s)", e.Operator, e.Path)
}

// Check walks a filter and reports the first operator the policy forbids.
func Check(v *Value, cfg Policy) error {
	return checkNode(v, cfg, "$")
}

func checkNode(v *Value, cfg Policy, path string) error {
	if v == nil || v.Kind != Object {
		return nil
	}
	for i := range v.Members {
		m := &v.Members[i]
		if cfg.Strict && isDeniedOperator(m.Key) {
			return &OperatorError{Operator: m.Key, Path: path + "." + m.Key}
		}
		if err := checkNode(m.Value, cfg, path+"."+m.Key); err != nil {
			return err
		}
	}
	return nil
}

func isDeniedOperator(key string) bool {
	switch key {
	case "$where", "$function", "$accumulator":
		return true
	}
	return false
}
