package policy

import "strings"

// ExpandVars replaces ${key} placeholders in s with the value of key in ctx.
// Placeholders whose key is absent are left untouched.
func ExpandVars(s string, ctx Context) string {
	if !strings.Contains(s, "${") {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for {
		start := strings.Index(s, "${")
		if start < 0 {
			b.WriteString(s)
			break
		}
		end := strings.Index(s[start:], "}")
		if end < 0 {
			b.WriteString(s)
			break
		}
		end += start
		b.WriteString(s[:start])
		key := s[start+2 : end]
		if vals, ok := ctx.Values(key); ok && len(vals) > 0 {
			b.WriteString(vals[0])
		} else {
			b.WriteString(s[start : end+1])
		}
		s = s[end+1:]
	}
	return b.String()
}

// ExpandStatement returns a copy of st with variables expanded in the policy
// values of its Condition block.
func ExpandStatement(st Statement, ctx Context) Statement {
	out := st
	out.Actions = append([]string(nil), st.Actions...)
	out.Resources = append([]string(nil), st.Resources...)
	if st.Condition == nil {
		return out
	}
	out.Condition = make(ConditionBlock, len(st.Condition))
	for op, entries := range st.Condition {
		keys := make(map[string][]string, len(entries))
		for key, vals := range entries {
			expanded := make([]string, len(vals))
			for i, v := range vals {
				expanded[i] = ExpandVars(v, ctx)
			}
			keys[key] = expanded
		}
		out.Condition[op] = keys
	}
	return out
}
