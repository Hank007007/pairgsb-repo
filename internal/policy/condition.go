package policy

import (
	"strconv"
	"strings"
	"time"
)

const (
	qualifierAny = "ForAnyValue:"
	qualifierAll = "ForAllValues:"
)

// EvalCondition reports whether every operator block in cond is satisfied by
// ctx. An empty condition is satisfied.
func EvalCondition(cond ConditionBlock, ctx Context) bool {
	for operator, entries := range cond {
		for key, policyValues := range entries {
			if !evalOperator(operator, key, policyValues, ctx) {
				return false
			}
		}
	}
	return true
}

func evalOperator(operator, key string, policyValues []string, ctx Context) bool {
	op := operator
	if strings.HasPrefix(op, qualifierAny) {
		op = strings.TrimPrefix(op, qualifierAny)
	} else if strings.HasPrefix(op, qualifierAll) {
		op = strings.TrimPrefix(op, qualifierAll)
	}

	if op == "Null" {
		return evalNull(key, policyValues, ctx)
	}

	requestValues, present := ctx.Values(key)
	if !present || len(requestValues) == 0 {
		return false
	}

	// Every qualifier requires all request values to satisfy the operator.
	for _, rv := range requestValues {
		if !compareAny(op, rv, policyValues) {
			return false
		}
	}
	return true
}

// evalNull reports whether the requested presence state matches the policy
// value.
func evalNull(key string, policyValues []string, ctx Context) bool {
	_, present := ctx.Values(key)
	wantPresent := true
	if len(policyValues) > 0 {
		wantPresent = strings.EqualFold(policyValues[0], "true")
	}
	return present == wantPresent
}

// compareAny reports whether rv satisfies op against at least one policy
// value.
func compareAny(op, rv string, policyValues []string) bool {
	switch op {
	case "StringEquals":
		for _, pv := range policyValues {
			if rv == pv {
				return true
			}
		}
		return false
	case "StringNotEquals":
		for _, pv := range policyValues {
			if rv != pv {
				return true
			}
		}
		return false
	case "StringLike":
		for _, pv := range policyValues {
			if globMatch(pv, rv) {
				return true
			}
		}
		return false
	case "StringNotLike":
		for _, pv := range policyValues {
			if !globMatch(pv, rv) {
				return true
			}
		}
		return false
	case "ArnLike":
		for _, pv := range policyValues {
			if globMatch(pv, rv) {
				return true
			}
		}
		return false
	case "ArnNotLike":
		for _, pv := range policyValues {
			if !globMatch(pv, rv) {
				return true
			}
		}
		return false
	case "IpAddress":
		for _, pv := range policyValues {
			if ipMatch(pv, rv) {
				return true
			}
		}
		return false
	case "NotIpAddress":
		for _, pv := range policyValues {
			if !ipMatch(pv, rv) {
				return true
			}
		}
		return false
	case "NumericEquals":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a == b })
	case "NumericNotEquals":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a != b })
	case "NumericLessThan":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a < b })
	case "NumericLessThanEquals":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a <= b })
	case "NumericGreaterThan":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a > b })
	case "NumericGreaterThanEquals":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a >= b })
	case "Bool":
		for _, pv := range policyValues {
			if strings.EqualFold(pv, rv) {
				return true
			}
		}
		return false
	case "DateLessThan":
		return dateCompare(rv, policyValues, func(a, b time.Time) bool { return a.Before(b) })
	case "DateLessThanEquals":
		return dateCompare(rv, policyValues, func(a, b time.Time) bool { return !a.After(b) })
	case "DateGreaterThan":
		return dateCompare(rv, policyValues, func(a, b time.Time) bool { return a.After(b) })
	case "DateGreaterThanEquals":
		return dateCompare(rv, policyValues, func(a, b time.Time) bool { return !a.Before(b) })
	}
	return false
}

func numericCompare(rv string, policyValues []string, cmp func(a, b float64) bool) bool {
	a, err := strconv.ParseFloat(rv, 64)
	if err != nil {
		return false
	}
	for _, pv := range policyValues {
		b, err := strconv.ParseFloat(pv, 64)
		if err != nil {
			continue
		}
		if cmp(a, b) {
			return true
		}
	}
	return false
}

func dateCompare(rv string, policyValues []string, cmp func(a, b time.Time) bool) bool {
	a, err := time.Parse(time.RFC3339, rv)
	if err != nil {
		return false
	}
	for _, pv := range policyValues {
		b, err := time.Parse(time.RFC3339, pv)
		if err != nil {
			continue
		}
		if cmp(a, b) {
			return true
		}
	}
	return false
}

func ipMatch(pattern, value string) bool {
	p := strings.TrimSpace(pattern)
	if i := strings.IndexByte(p, '/'); i >= 0 {
		p = p[:i]
	}
	return strings.HasPrefix(value, p)
}
