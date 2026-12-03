# caskwire design notes

## Purpose

caskwire is the only thing between the internal services and the shared
Redis instance. Services hand it a tenant name, a key, and sometimes a
value; caskwire frames the command, scopes the key to the tenant, and
returns the decoded reply. The server itself is tenant-unaware: every
guarantee about isolation is enforced here.

Two companion documents define the contracts:

* `docs/wire-protocol.md` — how bytes are framed and how replies are read.
* `docs/tenant-isolation.md` — how keys are namespaced and what callers may
  learn from an error.

This file describes the intended shape of the system and the behaviour each
part is responsible for. It intentionally does not prescribe code.

## Layers

```
caller ──> Client (facade, per tenant)
              │
              ├── Store       single-key and batch commands
              ├── ScriptRunner named server-side scripts
              │
              └─ ConnectionPool ──> socket + ReplyReader
```

### `wire/encode.py` — request framing

Turns a command name and its arguments into the exact bytes for one request.
The contract is §2.1: every argument is a bulk string with its byte length,
always, regardless of content. Payload bytes are transmitted untouched. The
module is the single place where request framing is decided; no other module
builds request bytes itself.

### `wire/reader.py` — reply decoding

Reads one complete reply at a time from a socket, buffering partial input.
It recognises the five reply kinds and the null forms, validates declared
lengths against limits before consuming payload, and reports protocol
failures as a distinct error type. When the stream cannot be parsed the
reader's connection is no longer trustworthy (§3.1, §3.4).

### `wire/pool.py` — connection reuse

Holds idle connections and lends them to callers. Reuse is only safe for a
connection whose last reply was fully consumed and well-formed. The pool is
where a connection's health is acted upon: a connection that has seen a
protocol failure is closed rather than returned to the idle list
(§3.4, §3.5). Both layers must agree on what "unusable" means.

### `keyspace.py` — namespace

Owns the mapping from (tenant, key) to a qualified key, the escape of glob
metacharacters in caller-supplied text, and validation of tenant names
(§4.1–§4.4). Every key that reaches the wire passes through this mapping,
including keys inside batches, patterns, and script `KEYS`.

### `store.py` — commands

Builds requests for GET/SET/MGET/DEL/SCAN and interprets replies. It decides
nothing about framing itself and nothing about prefixes itself: it delegates
framing to the encoder and qualification to the keyspace. Scan patterns are
caller patterns *within* a tenant, not patterns over the whole database.
Deletes take a list of caller keys, each of which is qualified.

### `scripts.py` — scripts

Holds the fixed Lua sources by name. Caller input is placed in ARGV, one
argument per value, and the `KEYS` list is derived from the tenant and key
by this module (§6.1–§6.3). The script source table is data, not something
callers can influence.

### `client.py` — facade

The public surface: `get`, `set`, `delete`, `mget`, `delete_many`, `scan`,
`counter`. It converts internal failures into the public error type, whose
message and attributes carry an error code only (§5.1–§5.3). Return shapes
are part of the public API and stay as they are.

## Behavioural checklist

When the implementation is correct, all of the following hold.

**Framing**

* Any key, value or argument — containing `\r\n`, `\n`, spaces, non-ASCII
  bytes, or empty — encodes to exactly one command with exactly the
  arguments supplied.
* A recording server sees one command per call, with the expected argument
  count, and replies one-for-one.

**Replies and connections**

* Only a fully consumed, well-formed reply leaves a connection reusable.
* An unknown prefix, a malformed length, a truncation, or EOF marks the
  connection bad; it is closed and never reaches the idle list.
* Consecutive calls never observe a neighbour's leftover bytes; the reply a
  caller receives is always the reply to its own command.

**Isolation**

* GET/SET/DEL/MGET operate only on qualified keys.
* SCAN constrains results to the tenant prefix; a caller pattern cannot
  widen the namespace.
* Glob metacharacters in caller-supplied keys and patterns are matched
  literally.
* Tenant names that are empty, contain `:`, or use characters outside the
  allowed set are rejected before any command is sent.
* Script `KEYS` are qualified by caskwire; ARGV entries are bulk-framed and
  never alter the argument count.

**Errors**

* Public errors expose a code. They contain no tenant name, no caller key,
  no sibling key from a batch, and no verbatim server text.

## Non-goals

The library does not create or administer Redis, does not encrypt values,
and does not implement transactions. It is a framing and namespacing layer.
