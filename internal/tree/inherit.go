package tree

import "aclwarden/internal/acl"

// Inherit computes the access ACL for a newly created child of a directory
// whose ACL is parentACL. isDir reports whether the child is a directory. mode
// is the permission argument of the create call.
//
// The child's access ACL is derived from the parent's default ACL. When the
// parent carries no default ACL the result is a minimal ACL built from mode.
// Directories additionally receive a default ACL copied from the parent's
// default ACL.
func Inherit(parentACL *acl.ACL, mode acl.Mode, isDir bool) *acl.ACL {
	child := &acl.ACL{}

	if parentACL == nil || len(parentACL.Default) == 0 {
		child.Access = minimalAccess(mode)
		if isDir {
			child.Default = copyEntries(child.Access)
			child.DefaultMaskPresent = child.MaskPresent
		}
		return child
	}

	parentMask, hasMaskEntry := parentACL.DefaultMask()
	hasMask := parentACL.DefaultMaskPresent || hasMaskEntry
	child.Access = inheritedAccess(parentACL.Default, mode, parentMask.Perm, hasMask)
	child.MaskPresent = hasMask

	if isDir {
		child.Default = copyEntries(parentACL.Default)
		child.DefaultMaskPresent = hasMask
	}
	return child
}

// inheritedAccess derives the child's access entries from the parent's default
// entries. The mode argument restricts the owner, group and other classes, and
// any inherited mask is retained and recomputed so that no group-class entry
// exceeds it.
func inheritedAccess(defaults []acl.Entry, mode acl.Mode, parentMask acl.Perm, hasMask bool) []acl.Entry {
	access := make([]acl.Entry, 0, len(defaults))
	maskIndex := -1
	for _, e := range defaults {
		if e.Tag == acl.TagMask {
			maskIndex = len(access)
			continue
		}

		out := e
		switch e.Tag {
		case acl.TagUser:
			if e.Name == "" {
				out.Perm &= mode.Owner
			} else {
				out.Perm &= mode.Group
			}
		case acl.TagGroup:
			out.Perm &= mode.Group
		case acl.TagOther:
			out.Perm &= mode.Other
		}

		if hasMask && groupClass(out) {
			out.Perm &= parentMask
		}
		access = append(access, out)
	}

	if !hasMask {
		return access
	}

	var mask acl.Perm
	for _, e := range access {
		if groupClass(e) {
			mask |= e.Perm
		}
	}
	entry := acl.Entry{Tag: acl.TagMask, Perm: mask}
	if maskIndex < 0 {
		return append(access, entry)
	}
	access = append(access, acl.Entry{})
	copy(access[maskIndex+1:], access[maskIndex:])
	access[maskIndex] = entry
	return access
}

// groupClass reports whether an entry belongs to the group class for the
// purpose of the ACL mask. The owner and other entries are outside it.
func groupClass(e acl.Entry) bool {
	if e.Tag == acl.TagGroup {
		return true
	}
	return e.Tag == acl.TagUser && e.Name != ""
}

func minimalAccess(mode acl.Mode) []acl.Entry {
	return []acl.Entry{
		{Tag: acl.TagUser, Perm: mode.Owner},
		{Tag: acl.TagGroup, Perm: mode.Group},
		{Tag: acl.TagOther, Perm: mode.Other},
	}
}

func copyEntries(entries []acl.Entry) []acl.Entry {
	if entries == nil {
		return nil
	}
	return append([]acl.Entry(nil), entries...)
}
