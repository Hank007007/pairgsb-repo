package policy

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"iamweave/internal/arn"
)

const (
	qualifierAny = "ForAnyValue:"
	qualifierAll = "ForAllValues:"
)

var knownConditionOperators = map[string]struct{}{
	"StringEquals":             {},
	"StringNotEquals":          {},
	"StringLike":               {},
	"StringNotLike":            {},
	"ArnLike":                  {},
	"ArnNotLike":               {},
	"IpAddress":                {},
	"NotIpAddress":             {},
	"NumericEquals":            {},
	"NumericNotEquals":         {},
	"NumericLessThan":          {},
	"NumericLessThanEquals":    {},
	"NumericGreaterThan":       {},
	"NumericGreaterThanEquals": {},
	"Bool":                     {},
	"DateLessThan":             {},
	"DateLessThanEquals":       {},
	"DateGreaterThan":          {},
	"DateGreaterThanEquals":    {},
	"Null":                     {},
}

type parsedOperator struct {
	qualifier string
	base      string
	ifExists  bool
}

func parseOperator(operator string) (parsedOperator, bool) {
	op := operator
	result := parsedOperator{}

	switch {
	case strings.HasPrefix(op, qualifierAny):
		result.qualifier = qualifierAny
		op = strings.TrimPrefix(op, qualifierAny)
	case strings.HasPrefix(op, qualifierAll):
		result.qualifier = qualifierAll
		op = strings.TrimPrefix(op, qualifierAll)
	}

	if strings.HasSuffix(op, "IfExists") {
		result.ifExists = true
		op = strings.TrimSuffix(op, "IfExists")
	}

	if _, ok := knownConditionOperators[op]; !ok {
		return parsedOperator{}, false
	}
	result.base = op
	return result, true
}

func validateConditionOperator(operator string) error {
	if _, ok := parseOperator(operator); !ok {
		return fmt.Errorf("unknown condition operator %q", operator)
	}
	return nil
}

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
	parsed, ok := parseOperator(operator)
	if !ok {
		return false
	}

	requestValues, present := ctx.Values(key)
	if parsed.ifExists && !present && parsed.base != "Null" {
		return true
	}
	if parsed.base == "Null" {
		return evalNull(key, policyValues, ctx)
	}
	if !present {
		return false
	}

	switch parsed.qualifier {
	case qualifierAny:
		for _, rv := range requestValues {
			if compareOne(parsed.base, rv, policyValues) {
				return true
			}
		}
		return false
	case qualifierAll:
		if len(requestValues) == 0 {
			return false
		}
		for _, rv := range requestValues {
			if !compareOne(parsed.base, rv, policyValues) {
				return false
			}
		}
		return true
	default:
		for _, rv := range requestValues {
			if compareOne(parsed.base, rv, policyValues) {
				return true
			}
		}
		return false
	}
}

// evalNull reports whether the requested presence state matches the policy
// value. "true" means the key must be absent; "false" means it must exist.
func evalNull(key string, policyValues []string, ctx Context) bool {
	_, present := ctx.Values(key)
	for _, pv := range policyValues {
		wantPresent := !strings.EqualFold(pv, "true")
		if present == wantPresent {
			return true
		}
	}
	return false
}

// compareOne reports whether a single request value satisfies op against the
// policy values. Negated operators require every policy value to be the
// opposite of the request value.
func compareOne(op, rv string, policyValues []string) bool {
	switch op {
	case "StringEquals":
		return anyString(policyValues, func(pv string) bool { return rv == pv })
	case "StringNotEquals":
		return allStrings(policyValues, func(pv string) bool { return rv != pv })
	case "StringLike":
		return anyString(policyValues, func(pv string) bool { return globMatch(pv, rv) })
	case "StringNotLike":
		return allStrings(policyValues, func(pv string) bool { return !globMatch(pv, rv) })
	case "ArnLike":
		return anyString(policyValues, func(pv string) bool { return arnLike(pv, rv) })
	case "ArnNotLike":
		return allStrings(policyValues, func(pv string) bool { return !arnLike(pv, rv) })
	case "IpAddress":
		return anyString(policyValues, func(pv string) bool { return ipMatch(pv, rv) })
	case "NotIpAddress":
		return allStrings(policyValues, func(pv string) bool { return !ipMatch(pv, rv) })
	case "NumericEquals":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a == b })
	case "NumericNotEquals":
		return numericNotEquals(rv, policyValues)
	case "NumericLessThan":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a < b })
	case "NumericLessThanEquals":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a <= b })
	case "NumericGreaterThan":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a > b })
	case "NumericGreaterThanEquals":
		return numericCompare(rv, policyValues, func(a, b float64) bool { return a >= b })
	case "Bool":
		return anyString(policyValues, func(pv string) bool { return strings.EqualFold(pv, rv) })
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

func anyString(values []string, match func(string) bool) bool {
	for _, v := range values {
		if match(v) {
			return true
		}
	}
	return false
}

func allStrings(values []string, match func(string) bool) bool {
	if len(values) == 0 {
		return false
	}
	for _, v := range values {
		if !match(v) {
			return false
		}
	}
	return true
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

func numericNotEquals(rv string, policyValues []string) bool {
	a, err := strconv.ParseFloat(rv, 64)
	if err != nil {
		return false
	}
	found := false
	for _, pv := range policyValues {
		b, err := strconv.ParseFloat(pv, 64)
		if err != nil {
			continue
		}
		found = true
		if a == b {
			return false
		}
	}
	return found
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
	ip := net.ParseIP(strings.TrimSpace(value))
	if ip == nil {
		return false
	}

	p := strings.TrimSpace(pattern)
	if strings.Contains(p, "/") {
		_, network, err := net.ParseCIDR(p)
		if err != nil {
			return false
		}
		return network.Contains(ip)
	}

	policyIP := net.ParseIP(p)
	if policyIP == nil {
		return false
	}
	return policyIP.Equal(ip)
}

func arnLike(pattern, value string) bool {
	pa, err := arn.Parse(pattern)
	if err != nil {
		return false
	}
	va, err := arn.Parse(value)
	if err != nil {
		return false
	}
	return arnSegmentsMatch(pa, va)
}
