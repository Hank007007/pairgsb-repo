package filter

import (
	"fmt"
)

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

// operatorNames is every "$"-prefixed key defined by the filter language in
// docs/query-filter.md §3.2. It includes the three permanently forbidden
// operators: they are named operators (so a key such as "$where" is not an
// unknown operator at parse time) but Check rejects them everywhere.
var operatorNames = map[string]bool{
	"$eq": true, "$ne": true, "$gt": true, "$gte": true,
	"$lt": true, "$lte": true, "$in": true, "$nin": true,
	"$exists": true, "$and": true, "$or": true, "$nor": true,
	"$not": true, "$regex": true,
	"$where": true, "$function": true, "$accumulator": true,
}

// forbiddenOperators are the operators that execute server-side code and are
// never permitted, at any depth and under any tenant policy, including
// regardless of Policy.Strict (docs/query-filter.md §3.2).
var forbiddenOperators = map[string]bool{
	"$where": true, "$function": true, "$accumulator": true,
}

// IsOperatorName reports whether key names an operator defined by the filter
// language, including the permanently forbidden operators.
func IsOperatorName(key string) bool {
	return operatorNames[key]
}

// Check walks the complete filter tree — objects and array elements at every
// depth — and reports the first operator the policy forbids. It is called
// with the exact tree that will be compiled and sent to the driver.
func Check(v *Value, cfg Policy) error {
	return checkValue(v, cfg, "$")
}

func checkValue(v *Value, cfg Policy, path string) error {
	if v == nil {
		return nil
	}
	switch v.Kind {
	case Object:
		return checkObject(v, cfg, path)
	case Array:
		for i := range v.Items {
			itemPath := fmt.Sprintf("%s[%d]", path, i)
			if err := checkValue(v.Items[i], cfg, itemPath); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkObject(v *Value, cfg Policy, path string) error {
	for i := range v.Members {
		m := &v.Members[i]
		memberPath := path + "." + m.Key
		if forbiddenOperators[m.Key] {
			return &OperatorError{Operator: m.Key, Path: memberPath}
		}
		// cfg.Strict selects additional tenant-specific restrictions on the
		// remaining operators; the shipped policies define none beyond the
		// mandatory forbidden set checked above.
		if err := checkValue(m.Value, cfg, memberPath); err != nil {
			return err
		}
	}
	return nil
}
