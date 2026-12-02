package acl

import "strings"

// Perm is a permission bit set.
type Perm uint8

const (
	Read Perm = 1 << iota
	Write
	Exec
)

// AllPerms is the permission set containing read, write and execute.
const AllPerms = Read | Write | Exec

// String renders a permission set in the rwx form.
func (p Perm) String() string {
	var b strings.Builder
	for _, bit := range []struct {
		mask Perm
		ch   byte
	}{{Read, 'r'}, {Write, 'w'}, {Exec, 'x'}} {
		if p&bit.mask != 0 {
			b.WriteByte(bit.ch)
		} else {
			b.WriteByte('-')
		}
	}
	return b.String()
}

// Has reports whether p contains every bit of want.
func (p Perm) Has(want Perm) bool {
	return p&want == want
}

// ParsePerm parses the rwx form of a permission set. A dash denotes an absent
// bit. At most three characters are accepted.
func ParsePerm(s string) (Perm, error) {
	if len(s) != 3 {
		return 0, ErrInvalidPermission
	}
	var p Perm
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case 'r':
			p |= Read
		case 'w':
			p |= Write
		case 'x':
			p |= Exec
		case '-':
		default:
			return 0, ErrInvalidPermission
		}
	}
	return p, nil
}

// Cred is the identity of a caller.
//
// UID is the numeric user id, GID the primary group id. Groups carries the
// supplementary group ids. User and GroupNames carry the login name and group
// names, which may be used to match named ACL entries.
type Cred struct {
	UID        uint32
	GID        uint32
	User       string
	Groups     []uint32
	GroupNames []string
}

// Mode is the permission argument supplied to a create call. Each class of
// the resulting ACL is restricted by the corresponding field.
type Mode struct {
	Owner Perm
	Group Perm
	Other Perm
}
