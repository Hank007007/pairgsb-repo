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

// effectivePerms returns the union of the permissions of every entry that
// matches the credential.
func effectivePerms(cred Cred, a *ACL, ownerUID, ownerGID uint32) Perm {
	var p Perm
	for _, e := range a.Access {
		if !entryMatches(e, cred, ownerUID, ownerGID) {
			continue
		}
		if e.Tag == TagMask {
			continue
		}
		if subjectToMask(e) {
			p |= maskedPerms(a, e)
			continue
		}
		p |= e.Perm
	}
	return p
}

// maskedPerms applies the ACL mask to an entry that is subject to it.
func maskedPerms(a *ACL, e Entry) Perm {
	if !a.MaskPresent {
		return AllPerms
	}
	if e.Tag == TagGroup && e.Name != "" {
		if m, ok := a.Mask(); ok {
			return e.Perm & m.Perm
		}
	}
	return e.Perm
}

// subjectToMask reports whether an entry participates in masking.
func subjectToMask(e Entry) bool {
	if e.Tag == TagUser && e.Name != "" {
		return true
	}
	if e.Tag == TagGroup {
		return true
	}
	return false
}

func entryMatches(e Entry, cred Cred, ownerUID, ownerGID uint32) bool {
	switch e.Tag {
	case TagUser:
		if e.Name == "" {
			return cred.UID == ownerUID
		}
		return qualifierMatches(e.Name, cred.UID, cred.User)
	case TagGroup:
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
	case TagOther:
		return true
	}
	return false
}
