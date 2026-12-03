# caskwire wire protocol

caskwire speaks RESP over a plain TCP socket. This document specifies the
wire contract the implementation must honour. It deliberately says nothing
about how the code is organised.

## 1. Framing overview

A client connection alternates strictly between two states: it is either
sending complete commands, or waiting for the complete reply of the command
it last sent. A connection is never used for a new command while a previous
reply is still outstanding.

## 2. Requests

### 2.1 Every argument is a bulk string

A request is a RESP array whose first element is the command name and whose
remaining elements are the arguments:

```
*<argc>\r\n
$<len>\r\n<bytes>\r\n
...
```

Every element — the command name included — must be framed as a bulk
string with an exact byte length. The client must never build an inline
command line (arguments separated by spaces and terminated by CRLF), and
must never choose the framing based on the contents of the arguments.

This requirement holds for arbitrary payloads. A key or value that contains
a space, `\n`, `\r\n`, a NUL byte, non-ASCII text, or nothing at all (an
empty string, encoded as `$0\r\n\r\n`) is still exactly one argument of
exactly one command. Payload bytes are transferred verbatim and are never
escaped, trimmed or re-encoded.

### 2.2 One command per request

The bytes produced for one call correspond to exactly one command on the
wire. A payload that happens to contain separator bytes must not cause the
server to observe an additional command or an additional argument.

### 2.3 Arguments and arity

The number of elements in the array equals the number of arguments passed
to the call. Arguments are not split, joined or reordered.

## 3. Replies

### 3.1 Consume exactly one reply per command

After sending a command the client reads one complete reply before it may
send another command on that connection. A reply is complete only when its
final byte (the CRLF that terminates a simple string, error, integer or bulk
string; or the last element of a multi-bulk) has been consumed. Partial
reads are buffered until the reply is complete.

The five reply prefixes are:

| Prefix | Meaning |
| --- | --- |
| `+` | simple string |
| `-` | error |
| `:` | integer |
| `$` | bulk string, or null bulk (`$-1`) |
| `*` | array, or null array (`*-1`) |

Bulk and array headers carry a decimal length. Lengths are parsed as
signed integers; `-1` denotes null. Any other negative value is malformed.

### 3.2 Length limits

Declared lengths are validated against the implementation's limits before
any payload sized by that length is read or allocated. A declared length
above the limit is a protocol failure, not a reason to keep reading.

### 3.3 Error replies

An error reply (`-ERR ...`, `-WRONGTYPE ...`, `-MOVED ...`) is a well-formed,
completely consumed reply. It is surfaced to the caller as an error whose
public representation is an error code only; see the isolation document.

### 3.4 A failed parse invalidates the connection

If the stream cannot be parsed — an unknown prefix byte, a length that is
not a valid integer, a bulk payload that is not CRLF-terminated, or EOF in
the middle of a reply — the connection is in an unknown state: there may be
unread bytes from the failed reply, or bytes that belong to a reply nobody
will ever read.

Such a connection must be marked unusable, closed, and must never be
returned to the idle pool or handed to another caller. The error is
reported to the caller; the next operation obtains a fresh connection.

A connection whose reply was fully consumed and well-formed may be reused.

### 3.5 Reuse safety

Connection reuse must never let one caller observe bytes left behind by a
previous caller. The pool and the reader share responsibility for this: a
connection that has seen a protocol failure is discarded by both.

## 4. Timeouts and shutdown

Socket timeouts while waiting for a reply are treated the same as a
truncated reply: the connection is not reusable. Closing a pool closes every
idle connection it holds.
