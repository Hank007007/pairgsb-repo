package acl

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// Tag identifies the class of an ACL entry.
type Tag int

const (
	TagUser Tag = iota
	TagGroup
	TagMask
	TagOther
)

// String renders the tag in the text ACL vocabulary.
func (t Tag) String() string {
	switch t {
	case TagUser:
		return "user"
	case TagGroup:
		return "group"
	case TagMask:
		return "mask"
	case TagOther:
		return "other"
	}
	return "unknown"
}

// Entry is a single ACL entry.
//
// Name is the qualifier of a named user or named group entry and is empty for
// the owner entry, the owning group entry, the mask entry and the other entry.
type Entry struct {
	Tag  Tag
	Name string
	Perm Perm
}

// Named reports whether the entry is a named user or named group entry.
func (e Entry) Named() bool {
	return (e.Tag == TagUser || e.Tag == TagGroup) && e.Name != ""
}

// String renders the entry in the text ACL vocabulary, without any default
// prefix.
func (e Entry) String() string {
	parts := []string{e.Tag.String(), e.Name, e.Perm.String()}
	return strings.Join(parts, ":")
}

// ACL is a parsed access control list.
//
// Access holds the access entries in the order they appeared in the text.
// Default holds the default entries of a directory in the order they appeared.
// MaskPresent records whether an access-level mask entry was present.
// DefaultMaskPresent records whether a default mask entry was present.
type ACL struct {
	Access             []Entry
	Default            []Entry
	MaskPresent        bool
	DefaultMaskPresent bool
}

// Errors returned by parsing and evaluation.
var (
	ErrInvalidPermission = errors.New("acl: invalid permission")
	ErrInvalidEntry      = errors.New("acl: invalid entry")
	ErrDuplicateEntry    = errors.New("acl: duplicate entry")
)

// Parse parses the text form of an ACL. Each line holds one entry. Blank lines
// and lines beginning with '#' are ignored. Entries prefixed with "default:"
// populate the default ACL, all others populate the access ACL.
func Parse(text string) (*ACL, error) {
	a := &ACL{}
	seen := map[string]bool{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		e, isDefault, err := parseEntry(line)
		if err != nil {
			return nil, fmt.Errorf("%w: %q", err, line)
		}
		key := entryKey(e, isDefault)
		if seen[key] {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateEntry, line)
		}
		seen[key] = true
		if isDefault {
			a.Default = append(a.Default, e)
			if e.Tag == TagMask {
				a.DefaultMaskPresent = true
			}
		} else {
			a.Access = append(a.Access, e)
			if e.Tag == TagMask {
				a.MaskPresent = true
			}
		}
	}
	if hasNamedEntries(a.Access) && !a.MaskPresent {
		return nil, fmt.Errorf("%w: named entries require an access mask", ErrInvalidEntry)
	}
	if hasNamedEntries(a.Default) && !a.DefaultMaskPresent {
		return nil, fmt.Errorf("%w: named entries require a default mask", ErrInvalidEntry)
	}
	return a, nil
}

func hasNamedEntries(entries []Entry) bool {
	for _, e := range entries {
		if e.Named() {
			return true
		}
	}
	return false
}

func entryKey(e Entry, isDefault bool) string {
	prefix := "access"
	if isDefault {
		prefix = "default"
	}
	return prefix + "\x00" + e.Tag.String() + "\x00" + e.Name
}

func parseEntry(line string) (Entry, bool, error) {
	parts := strings.Split(line, ":")
	isDefault := false
	if len(parts) > 0 && parts[0] == "default" {
		isDefault = true
		parts = parts[1:]
	}
	if len(parts) != 3 {
		return Entry{}, false, ErrInvalidEntry
	}
	tagText, name, permText := parts[0], parts[1], parts[2]

	var tag Tag
	switch tagText {
	case "user":
		tag = TagUser
	case "group":
		tag = TagGroup
	case "mask":
		tag = TagMask
	case "other":
		tag = TagOther
	default:
		return Entry{}, false, ErrInvalidEntry
	}

	if tag == TagMask || tag == TagOther {
		if name != "" {
			return Entry{}, false, ErrInvalidEntry
		}
	}
	if tag == TagUser || tag == TagGroup {
		// The empty qualifier denotes the owner or owning group entry; a
		// non-empty qualifier denotes a named entry.
		if name != "" && strings.ContainsAny(name, " \t:") {
			return Entry{}, false, ErrInvalidEntry
		}
	}

	p, err := ParsePerm(permText)
	if err != nil {
		return Entry{}, false, err
	}
	return Entry{Tag: tag, Name: name, Perm: p}, isDefault, nil
}

// Owner returns the owner entry (user::) of the access ACL and whether it is
// present.
func (a *ACL) Owner() (Entry, bool) {
	return findEntry(a.Access, TagUser, "")
}

// OwningGroup returns the owning group entry (group::) of the access ACL and
// whether it is present.
func (a *ACL) OwningGroup() (Entry, bool) {
	return findEntry(a.Access, TagGroup, "")
}

// Mask returns the access mask entry and whether it is present.
func (a *ACL) Mask() (Entry, bool) {
	return findEntry(a.Access, TagMask, "")
}

// Other returns the other entry (other::) of the access ACL and whether it is
// present.
func (a *ACL) Other() (Entry, bool) {
	return findEntry(a.Access, TagOther, "")
}

// NamedUsers returns the named user entries of the access ACL.
func (a *ACL) NamedUsers() []Entry {
	return collectEntries(a.Access, TagUser)
}

// NamedGroups returns the named group entries of the access ACL.
func (a *ACL) NamedGroups() []Entry {
	return collectEntries(a.Access, TagGroup)
}

// DefaultOwner returns the default owner entry and whether it is present.
func (a *ACL) DefaultOwner() (Entry, bool) {
	return findEntry(a.Default, TagUser, "")
}

// DefaultOwningGroup returns the default owning group entry and whether it is
// present.
func (a *ACL) DefaultOwningGroup() (Entry, bool) {
	return findEntry(a.Default, TagGroup, "")
}

// DefaultMask returns the default mask entry and whether it is present.
func (a *ACL) DefaultMask() (Entry, bool) {
	return findEntry(a.Default, TagMask, "")
}

// DefaultOther returns the default other entry and whether it is present.
func (a *ACL) DefaultOther() (Entry, bool) {
	return findEntry(a.Default, TagOther, "")
}

// DefaultNamedUsers returns the named user entries of the default ACL.
func (a *ACL) DefaultNamedUsers() []Entry {
	return collectEntries(a.Default, TagUser)
}

// DefaultNamedGroups returns the named group entries of the default ACL.
func (a *ACL) DefaultNamedGroups() []Entry {
	return collectEntries(a.Default, TagGroup)
}

func findEntry(entries []Entry, tag Tag, name string) (Entry, bool) {
	for _, e := range entries {
		if e.Tag == tag && e.Name == name {
			return e, true
		}
	}
	return Entry{}, false
}

func collectEntries(entries []Entry, tag Tag) []Entry {
	var out []Entry
	for _, e := range entries {
		if e.Tag == tag && e.Name != "" {
			out = append(out, e)
		}
	}
	return out
}

// qualifierMatches reports whether an ACL entry qualifier refers to the given
// numeric id or name. A qualifier is matched by name when it is not a number
// and by numeric id when it is.
func qualifierMatches(qualifier string, id uint32, name string) bool {
	if qualifier == "" {
		return false
	}
	if n, err := strconv.ParseUint(qualifier, 10, 32); err == nil {
		return uint32(n) == id
	}
	return name != "" && qualifier == name
}
