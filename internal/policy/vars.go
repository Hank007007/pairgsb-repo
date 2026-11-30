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

// ExpandStatement returns a copy of st with variables expanded in actions,
// resources, and condition policy values. NotAction and NotResource are left
// untouched.
func ExpandStatement(st Statement, ctx Context) Statement {
	out := st
	out.Actions = make([]string, len(st.Actions))
	for i, action := range st.Actions {
		out.Actions[i] = ExpandVars(action, ctx)
	}
	out.Resources = make([]string, len(st.Resources))
	for i, resource := range st.Resources {
		out.Resources[i] = ExpandVars(resource, ctx)
	}
	out.NotActions = append([]string(nil), st.NotActions...)
	out.NotResources = append([]string(nil), st.NotResources...)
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
