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

	child.Access = copyEntries(parentACL.Default)
	child.MaskPresent = parentACL.DefaultMaskPresent

	if isDir {
		child.Default = copyEntries(parentACL.Default)
		child.DefaultMaskPresent = parentACL.DefaultMaskPresent
	}
	return child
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
	out := make([]acl.Entry, 0, len(entries))
	for _, e := range entries {
		if e.Tag == acl.TagMask {
			continue
		}
		out = append(out, e)
	}
	return out
}
