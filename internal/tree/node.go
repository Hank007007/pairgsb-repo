package tree

import "aclwarden/internal/acl"

// Kind distinguishes a file from a directory in the tree.
type Kind int

const (
	File Kind = iota
	Dir
)

// Node is a node in the in-memory tree served by the gateway.
//
// Name is the path component. Parent is nil for the root. ACL is the node's
// access ACL; DirDefault carries the default ACL when the node is a directory.
// Version increments whenever the node's ACL or mode changes.
type Node struct {
	ID      uint64
	Name    string
	Kind    Kind
	UID     uint32
	GID     uint32
	ACL     *acl.ACL
	Version uint64

	Parent   *Node
	Children map[string]*Node
}

// NewDir returns a directory node with the given access ACL and default ACL.
func NewDir(id uint64, name string, uid, gid uint32, access, def *acl.ACL) *Node {
	n := &Node{ID: id, Name: name, Kind: Dir, UID: uid, GID: gid, ACL: access}
	if def != nil {
		n.ACL.Default = def.Default
		n.ACL.DefaultMaskPresent = def.DefaultMaskPresent
	}
	n.Children = map[string]*Node{}
	return n
}

// NewFile returns a file node with the given access ACL.
func NewFile(id uint64, name string, uid, gid uint32, access *acl.ACL) *Node {
	return &Node{ID: id, Name: name, Kind: File, UID: uid, GID: gid, ACL: access}
}

// AddChild attaches child to n under its name.
func (n *Node) AddChild(child *Node) {
	if n.Children == nil {
		n.Children = map[string]*Node{}
	}
	child.Parent = n
	n.Children[child.Name] = child
}

// Create adds a child under n, computing its ACL by inheritance from n and the
// supplied mode. It returns the new node.
func (n *Node) Create(id uint64, name string, kind Kind, uid, gid uint32, mode acl.Mode) *Node {
	inherited := Inherit(n.ACL, mode, kind == Dir)
	var child *Node
	if kind == Dir {
		child = NewDir(id, name, uid, gid, inherited, inherited)
	} else {
		child = NewFile(id, name, uid, gid, inherited)
	}
	n.AddChild(child)
	return child
}

// Lookup resolves a slash-separated path relative to n, returning the node and
// the chain of directories traversed to reach it (the ancestors, from the
// receiver down to the target's parent).
func (n *Node) Lookup(path string) (*Node, []*Node) {
	cur := n
	var ancestors []*Node
	if cur.Kind == Dir {
		ancestors = append(ancestors, cur)
	}
	for _, part := range splitPath(path) {
		next, ok := cur.Children[part]
		if !ok {
			return nil, ancestors
		}
		cur = next
		if cur.Kind == Dir {
			ancestors = append(ancestors, cur)
		}
	}
	return cur, ancestors
}

func splitPath(path string) []string {
	var parts []string
	cur := ""
	for _, r := range path {
		if r == '/' {
			if cur != "" {
				parts = append(parts, cur)
				cur = ""
			}
			continue
		}
		cur += string(r)
	}
	if cur != "" {
		parts = append(parts, cur)
	}
	return parts
}

// SetACL replaces the access ACL and increments the node's version.
func (n *Node) SetACL(a *acl.ACL) {
	n.ACL = a
	n.Version++
}

// SetMode installs a minimal access ACL derived from mode and increments the
// node's version.
func (n *Node) SetMode(mode acl.Mode) {
	n.ACL = &acl.ACL{Access: []acl.Entry{
		{Tag: acl.TagUser, Perm: mode.Owner},
		{Tag: acl.TagGroup, Perm: mode.Group},
		{Tag: acl.TagOther, Perm: mode.Other},
	}}
	n.Version++
}
