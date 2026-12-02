# aclwarden design notes

aclwarden sits in front of an object-storage gateway and answers permission
questions for the NFS and SMB front ends. Each request carries the caller's
uid, primary gid, supplementary gids, the target inode and the operation being
attempted. aclwarden answers whether the operation is permitted, based on the
POSIX ACL attached to the inode.

The normative behaviour lives in `docs/acl-semantics.md`. This file describes
the components and the responsibilities they must fulfil; it deliberately does
not prescribe an implementation.

## Components

### `internal/acl/parse.go`

Parses the text form of an ACL into the in-memory representation, and exposes
that representation. A parsed ACL records the ordered entries and whether a
mask entry was present, in addition to the entries themselves.

Parsing is responsible for rejecting malformed ACLs. In particular, an ACL
that carries named user or named group entries without a mask entry is
malformed (§3.2), and an ACL with duplicate entries, an unknown tag, or an
invalid permission string is likewise malformed. Default entries are parsed
alongside access entries and remain distinguishable from them.

### `internal/acl/perm.go`

Defines the permission bit type, the credential type (uid, primary gid,
supplementary gids), and the operations the gateway can evaluate (for example
read, write, execute, and directory listing).

### `internal/acl/eval.go`

Computes the effective permission set of a credential on an ACL. It exports
two entry points:

- `Check`, which evaluates using the caller's uid and primary gid;
- `CheckWithGroups`, which additionally considers the caller's supplementary
  gids.

Both entry points must implement the matching rules of §2 and the masking rules
of §3, including the distinction between a minimal ACL (no mask, no named
entries), a non-minimal ACL with a mask, and the rejection of a non-minimal ACL
without a mask at parse time.

### `internal/tree/inherit.go`

Computes the ACL a newly created child receives, given the parent directory's
default ACL and the `mode` argument of the create call. It must implement §4.2:
access entries derived from the parent's default entries, `mode` applied to the
owner/group/other classes, and a mask retained and recomputed when the parent's
default ACL had one. `mkdir` additionally gives the new directory a default ACL
copied from the parent's default ACL.

### `internal/gateway/handler.go`

The gateway-facing layer. It receives requests naming a path or inode, walks
the ancestor chain, resolves the target node, evaluates the caller's effective
permissions on each directory that must be searched (§6.1), evaluates the
target for the requested operation, and caches decisions for the duration of
a request.

The cache must key decisions by node identity, ACL version, caller uid, the
caller's full gid set, and the requested bits (§7.2), and any ACL or mode change
must invalidate the affected entries (§7.4).

## Data flow

1. A request arrives at the handler with a caller identity and a path.
2. The handler resolves each component of the path through the tree, checking
   execute permission on every directory it traverses.
3. The target node's ACL is evaluated for the requested operation using the
   caller's full credential, including supplementary groups.
4. The result is cached under a key that captures the whole question, and
   returned to the front end.

## Conformance

The behaviour described in `docs/acl-semantics.md` is the contract. The tests
in the repository exercise straightforward single-caller, single-entry cases;
the semantics document is the reference for the cases those tests do not
cover.
