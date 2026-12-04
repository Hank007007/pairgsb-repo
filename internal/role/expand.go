package role

import (
	"sort"
	"strings"
)

// Expansion holds the certificate values derived from a role and the caller's
// group membership.
type Expansion struct {
	User          string
	Groups        []string
	Principals    []string
	SourceAddress string
	PermitPTY     string
	ForceCommand  string
}

// Expand renders the role's principal templates for user and groups. The
// {user} placeholder is replaced with the account name and {group} with each
// group in turn. Duplicate principals are collapsed and the result is sorted.
func Expand(r Role, user string, groups []string) Expansion {
	seen := make(map[string]struct{})
	principals := make([]string, 0, len(r.PrincipalTemplates)*(len(groups)+1))
	add := func(v string) {
		v = strings.TrimSpace(v)
		if v == "" {
			return
		}
		if _, ok := seen[v]; ok {
			return
		}
		seen[v] = struct{}{}
		principals = append(principals, v)
	}

	for _, tpl := range r.PrincipalTemplates {
		if strings.Contains(tpl, "{group}") {
			for _, g := range groups {
				add(strings.NewReplacer("{user}", user, "{group}", g).Replace(tpl))
			}
			continue
		}
		add(strings.ReplaceAll(tpl, "{user}", user))
	}
	sort.Strings(principals)

	permitPTY := "no"
	if r.AllowPTY {
		permitPTY = "yes"
	}

	return Expansion{
		User:          user,
		Groups:        append([]string(nil), groups...),
		Principals:    principals,
		SourceAddress: strings.Join(r.SourceCIDRs, ","),
		PermitPTY:     permitPTY,
		ForceCommand:  r.DefaultForceCommand,
	}
}
