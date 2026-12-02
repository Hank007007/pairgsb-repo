# ACL semantics

aclwarden decides whether a caller may perform an operation on a node, based on
the node's POSIX ACL and the caller's credentials. This document defines the
required behaviour. It is normative: the implementation is expected to conform
to it, and conformance is judged against these clauses.

## 1. Notation and terms

An ACL is an ordered list of entries. Each entry has a *tag type*, an optional
*qualifier* (a user or group name), and a permission bit set drawn from
`r`, `w`, `x`.

| Tag type      | Qualifier | Example            |
|---------------|-----------|--------------------|
| `user`        | absent    | `user::rwx`        |
| `user`        | present   | `user:alice:r--`   |
| `group`       | absent    | `group::r-x`       |
| `group`       | present   | `group:dev:rw-`    |
| `mask`        | absent    | `mask::r-x`        |
| `other`       | absent    | `other::---`       |

A *named* entry is a `user` or `group` entry that carries a qualifier. The
*owner* entry is `user::`; the *owning group* entry is `group::`.

Permissions are additive across operations, so a caller may request several
bits at once (for example `OPEN` may request read while a `readdir` requests
read and execute).

## 2. Entry matching

### 2.1 Entry order

Within one ACL the entries are conventionally emitted in the order owner,
named users, owning group, named groups, mask, other. This ordering is a
presentation convention; matching is governed by §2.2.

### 2.2 Match categories

Matching proceeds by category, in the following order:

1. If the caller's uid equals the owner of the node, only the owner entry
   (`user::`) is consulted.
2. Otherwise, if the ACL contains a named user entry whose qualifier is the
   caller's uid, only that entry is consulted.
3. Otherwise, if the caller's primary gid or any of the caller's supplementary
   gids matches the owning group entry (`group::`) or a named group entry,
   the matching group entries are consulted. All group entries that match the
   caller are combined according to §3.1 before the result is taken.
4. Otherwise, the `other` entry is consulted.

The first category that yields a match decides the permission set. Categories
after it are not consulted, and permission bits are **not** accumulated across
categories. In particular, a named user whose entry grants only `r` does not
gain additional bits from a group entry that also matches the caller's groups.

## 3. The mask

### 3.1 What the mask covers

When a mask entry is present, it intersects the permission set of every entry
that participates in matching other than the owner entry and the `other`
entry. Concretely, the effective permissions are:

- the owner entry's bits, unchanged, when the owner entry matched;
- `other`'s bits, unchanged, when `other` matched;
- the matched named user entry's bits intersected with the mask;
- the union of the matched group entries' bits, intersected with the mask.

The mask is not restricted to named group entries. It is invalid to apply a
mask only to named groups while leaving named users and the owning group
unmasked.

### 3.2 ACLs without a mask

A minimal ACL (one that carries only the owner, owning-group and other entries)
has no mask. For such an ACL no masking is applied, because no entry is subject
to it.

An ACL that contains any named user or named group entry is a non-minimal ACL
and **must** carry a mask entry. An ACL that carries named entries but no mask
is malformed; parsing such a text ACL is an error and must not yield a usable
ACL. An ACL may also carry an explicit mask with no named entries; that is
well formed, and the mask then applies to the owning group entry.

## 4. Creation and default ACLs

### 4.1 Default entries

A directory may additionally carry a *default* ACL. Its entries use the same
tag types, written with a `default:` prefix (for example `default:user::rwx`).
A default ACL describes the ACL that new children created in the directory
should receive.

### 4.2 Inheritance on create and mkdir

When a child is created in a directory that has a default ACL:

- `mkdir` produces a child directory whose *access* ACL is built from the
  parent's default ACL. The child's default ACL is a copy of the parent's
  default ACL.
- creating a non-directory child produces a child whose access ACL is built
  from the parent's default ACL. The child has no default ACL.

When the parent has no default ACL, the child's access ACL is derived from the
`mode` argument passed to the create call, as a minimal ACL would be.

The inheritance rules are:

1. The `mode` argument supplied to the create call restricts the permissions
   that the new object receives. It is applied to the inherited entries: a bit
   that is clear in `mode` is clear in the resulting entry for every entry
   type except that the `mode` bits are applied to the entries that describe
   the object's owner class, group class and other class respectively, in the
   same way a kernel `open`/`mkdir` with a mode does.
2. If the parent's default ACL carries a mask, the child's access ACL carries a
   mask as well, and the mask is recomputed for the child from the inherited
   entries rather than copied verbatim when the inherited named entries would
   otherwise be reduced below the mask. The resulting mask must be consistent
   with the inherited entries, in the sense that no inherited entry's bits
   exceed the mask.
3. If the parent's default ACL carries a mask and any named entries, the
   child's ACL retains both; the mask must not be dropped during inheritance.
4. If the parent's default ACL has no mask (a minimal default ACL), the child's
   access ACL is minimal as well, and no mask is introduced.

## 5. Credentials

### 5.1 Primary identity

A caller is identified by a numeric uid and a primary gid. The uid is compared
against the owner of a node and against named user entries. The primary gid is
compared against the owning group entry and named group entries.

### 5.2 Ownership

The owner of a node is determined by the node's uid. Group ownership is
determined by the node's gid and is relevant only through the owning group
entry.

### 5.3 Supplementary groups

A caller may belong to additional groups beyond its primary gid. Every
supplementary gid participates in group matching exactly like the primary gid:
a named group entry whose qualifier corresponds to any of the caller's gids
matches, and the owning group entry matches when the node's gid equals any of
the caller's gids.

## 6. Path traversal

### 6.1 Execute on every ancestor

To reach a node at a path, the caller must be able to search every directory
on the path from the root down to and including the node's parent. Search
permission on a directory is the execute (`x`) bit of the caller's effective
permissions on that directory. If any ancestor directory denies execute, the
operation is denied, regardless of the permissions on the target itself.

The target node's own permissions are then evaluated for the requested
operation. For a directory that is itself the target of a lookup, execute is
required on the target as well as on its ancestors.

## 7. Decision caching

### 7.1 Scope

A gateway may cache decisions to avoid re-evaluating an ACL for every request.
A cached decision is valid only for the exact question that produced it.

### 7.2 Cache key

The cache key must include everything that can change the answer:

- the identity of the node (and the ACL generation / version of that node);
- the caller's uid;
- the caller's full set of gids, primary and supplementary;
- the requested permission bits.

### 7.3 ACL changes

Whenever a node's ACL or mode changes, any cached decision for that node is
stale and must not be served. A cache that is keyed without an ACL version
cannot distinguish the state before and after such a change.

### 7.4 Invalidation

A decision may be cached only while the inputs in §7.2 are unchanged. On any
change to a node's ACL, mode, or ownership, every cached decision for that node
is invalidated. A caller must never receive a decision that was computed for a
different caller or for an earlier ACL state.
