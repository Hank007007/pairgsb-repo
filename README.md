# aclwarden

aclwarden is the permission-decision layer in front of an object-storage
gateway. The NFS and SMB front ends hand it a caller identity (uid, primary gid,
supplementary gids) and a target inode, and it answers whether the caller may
perform the operation, based on the node's POSIX ACL.

## Layout

| Path | Contents |
|---|---|
| `internal/acl/parse.go` | Text ACL parser, the ACL representation, entry validation |
| `internal/acl/perm.go` | Permission bits, credentials, create mode |
| `internal/acl/eval.go` | Effective-permission evaluation (`Check`, `CheckWithGroups`) |
| `internal/tree/inherit.go` | Default-ACL inheritance for create/mkdir |
| `internal/tree/node.go` | In-memory node and path lookup |
| `internal/gateway/handler.go` | Gateway entry point and per-request decision cache |
| `docs/acl-semantics.md` | Normative ACL semantics |
| `docs/incident-reports.md` | Post-incident reviews |
| `docs/design.md` | Component design notes |

## ACL text format

```
user::rwx
user:alice:r--
group::r-x
group:dev:rw-
mask::r-x
other::---
default:user::rwx
default:group::r-x
default:other::---
```

Entries are one per line; blank lines and lines starting with `#` are ignored.
See `docs/acl-semantics.md` for the full semantics.

## Usage

```go
root := tree.NewDir(1, "/", 0, 0, accessACL, defaultACL)
h := gateway.NewHandler(root)
dec := h.Handle(gateway.Request{
    Cred: acl.Cred{UID: 1000, GID: 1000, Groups: []uint32{27}},
    Path: "/projects/report.txt",
    Want: acl.Read,
})
```

## Development

```
go test ./...
```
