# Tenant isolation

All tenants share one Redis instance. Isolation is provided entirely by this
library; the server has no notion of tenants. These rules are therefore
mandatory for every code path that reaches the store.

## 4.1 Namespace layout

A tenant's keys live under the prefix `<tenant>:`. A caller-visible key `k`
of tenant `t` is stored as `t:k`. Callers never see, and never supply,
qualified keys.

## 4.2 Every key in every command is qualified

There is no command for which an unqualified key may be sent. This includes
commands whose key argument is a pattern or a list:

* `GET`, `SET`, `DEL` — the key argument.
* `MGET` / `DEL` with several keys — every element of the list.
* `SCAN ... MATCH <pattern>` — the pattern must be constrained to the
  tenant's namespace, so a scan can only ever return that tenant's keys.
  A caller-supplied pattern is a pattern *within* the tenant namespace, not
  a replacement for it.
* Lua scripts — every `KEYS[n]` the script touches must be a qualified key
  belonging to the calling tenant. A caller supplies a key or key suffix,
  never the final `KEYS` value.

Bypassing qualification for even one command lets a tenant read, overwrite
or delete another tenant's data.

## 4.3 Tenant names

A tenant name must be validated before it is used to build a prefix. Names
are restricted to a conservative character set (lowercase letters, digits,
`_` and `-`, at least one character). In particular a name containing `:`
is rejected: it would make the prefix ambiguous and could be crafted to
collide with another tenant's namespace. An invalid tenant name is an
error, never a namespace.

## 4.4 Glob metacharacters are literal

`SCAN` patterns are glob patterns. The characters `*`, `?`, `[`, `]` and
`\` have special meaning to the matcher. When a caller asks for a key or a
pattern, those characters are data and must be escaped (`\` before each)
so the matcher treats them literally.

Because the tenant prefix is prepended to the caller's pattern, escaping
must be applied to the caller-supplied part and the prefix must remain a
valid literal glob. A pattern that is empty matches the tenant's own keys
according to the caller's intent; it must not widen the namespace.

## 4.5 Cross-tenant results

Results returned to a caller must belong to that caller's namespace. A scan
performed by tenant A must never return a key of tenant B. The shapes the
facade returns (a value, a list of values, a `(cursor, keys)` pair, an
integer count) are part of the public API and do not change.

## 5. Public errors

### 5.1 Internal detail stays internal

Errors surfaced through the public facade carry an error code only. The
message must not contain:

* the tenant name,
* the caller's key or any part of it, nor any other key from the same batch,
* the qualified key,
* the server's original reply text (`WRONGTYPE`, `MOVED <slot> <host>`, …),
  which may include key names and topology.

### 5.2 Codes

The public error type exposes a stable `code` attribute. Callers branch on
the code. Diagnostics belong in server-side logs, not in the exception
message.

### 5.3 Consistency across operations

The same rule applies to single-key reads, batch reads, scans, deletes and
script calls. A batch is not allowed to leak the names of its siblings when
one element fails.

## 6. Scripts

### 6.1 Scripts are server-side fixtures

Lua source is held by caskwire as a fixed table of named scripts; callers
select a script by name and cannot supply source. The script text, including
its `KEYS`/`ARGV` indices, is fixed.

### 6.2 User data travels in ARGV

Caller-supplied values — including key suffixes and TTLs — are passed as
`ARGV` elements, one element per value, and are transferred with the same
bulk-string framing as any other argument. Their content (spaces, newlines,
non-ASCII, empty strings) never changes the number or identity of arguments.

### 6.3 Keys are qualified before they reach a script

The `KEYS` list of a script invocation is computed by caskwire from the
caller's tenant and key. Callers cannot inject or redirect it.

## 7. Connection reuse and isolation

Isolation depends on a reply being matched to the command that caused it.
A connection that may hold an unread reply must not be reused; see
`wire-protocol.md` §3.4 and §3.5. Reusing such a connection silently returns
one tenant's data to another.
