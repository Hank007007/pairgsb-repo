package acl

// Check computes the effective permission set of cred on a, where ownerUID and
// ownerGID identify the owner and owning group of the node carrying the ACL.
// Only the caller's primary group participates in group matching.
func Check(cred Cred, a *ACL, ownerUID, ownerGID uint32) Perm {
	primary := cred
	primary.Groups = nil
	primary.GroupNames = nil
	return CheckWithGroups(primary, a, ownerUID, ownerGID)
}

// CheckWithGroups computes the effective permission set of cred on a, where
// ownerUID and ownerGID identify the owner and owning group of the node
// carrying the ACL. The caller's supplementary groups participate in group
// matching alongside the primary group.
func CheckWithGroups(cred Cred, a *ACL, ownerUID, ownerGID uint32) Perm {
	if a == nil {
		return 0
	}
	return effectivePerms(cred, a, ownerUID, ownerGID)
}

// effectivePerms selects the first matching category from §2.2 and returns
// that category's permission set. Permission bits are never accumulated
// across categories.
func effectivePerms(cred Cred, a *ACL, ownerUID, ownerGID uint32) Perm {
	if cred.UID == ownerUID {
		if owner, ok := a.Owner(); ok {
			return owner.Perm
		}
		return 0
	}

	for _, e := range a.Access {
		if e.Tag == TagUser && e.Name != "" && qualifierMatches(e.Name, cred.UID, cred.User) {
			return maskIfPresent(a, e.Perm)
		}
	}

	var groupPerms Perm
	matchedGroup := false
	for _, e := range a.Access {
		if e.Tag != TagGroup || !groupEntryMatches(e, cred, ownerGID) {
			continue
		}
		groupPerms |= e.Perm
		matchedGroup = true
	}
	if matchedGroup {
		return maskIfPresent(a, groupPerms)
	}

	if other, ok := a.Other(); ok {
		return other.Perm
	}
	return 0
}

// maskIfPresent intersects p with the access mask, when one is present.
func maskIfPresent(a *ACL, p Perm) Perm {
	if a.MaskPresent {
		if m, ok := a.Mask(); ok {
			return p & m.Perm
		}
	}
	return p
}

// groupEntryMatches reports whether the owning group or a named group entry
// matches any of the caller's groups.
func groupEntryMatches(e Entry, cred Cred, ownerGID uint32) bool {
	gids := make([]uint32, 0, len(cred.Groups)+1)
	gids = append(gids, cred.GID)
	gids = append(gids, cred.Groups...)

	if e.Name == "" {
		for _, g := range gids {
			if g == ownerGID {
				return true
			}
		}
		return false
	}
	for _, g := range gids {
		if qualifierMatches(e.Name, g, "") {
			return true
		}
	}
	for _, name := range cred.GroupNames {
		if name != "" && name == e.Name {
			return true
		}
	}
	return false
}
