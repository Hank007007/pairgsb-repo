# Event log fields

This document is the specification for the event shape accepted by
`notchlog.dispatch` and for the three wire formats it produces.  It states
the required behaviour only; the implementation lives in `notchlog/`.

## 3. Event model

### 3.1 Core fields

Every event is a plain `dict`.  The core fields are:

| field | type | meaning |
|---|---|---|
| `ts` | number or ISO-8601 string | event time |
| `host` | string | originating host |
| `app` | string | application name |
| `severity` | string | one of `debug`, `info`, `warning`, `error`, `critical` |
| `event` | string | routing key |
| `msg` | string | human readable message |
| `actor` | string | acting identity |
| `extra` | object | everything else |

The core field set is closed: any key that is not one of the seven names
above belongs to `extra` and must not be emitted as a top-level key.

Routing:

| `event` | sink |
|---|---|
| `auth` | RFC 5424 syslog (TCP) |
| `audit` | JSONL audit file |
| `alert` | CEF |
| `debug` | JSONL audit file |

## 4. Wire formats

### 4.1 RFC 5424 syslog

A line has the form

```
<PRI>1 TIMESTAMP HOST APP - - [SD-ID k="v" ...] MSG
```

`PRI` is `facility * 8 + severity`.  The structured data element uses the
ID `notchlog@32473`.

### 4.2 Escaping, per sink

**Syslog structured data.**  Within a `PARAM-VALUE`, the characters
`\`, `"` and `]` must be escaped as `\\`, `\"` and `\]`.  Within a
`PARAM-NAME`, ` `, `=`, `]` and `"` must not appear.  Consequently the
number of parameters and the element's shape must not change when a value
contains any of these characters.  In `MSG`, newline and carriage return
must be escaped so that a single event produces exactly one line.

**JSONL.**  Each event is exactly one JSON object on one line, terminated
by a single `\n`.  `json.dumps` already escapes control characters and
quotes, so the only requirement is that the serialised object is a single
line.  Core keys must never be overwritten: if `extra` contains a key with
the same name as a core field, that value must not replace the core value.
Unknown keys belong inside `extra`; they must not become top-level keys.

**CEF.**  The header is

```
CEF:0|vendor|product|version|event|name|severity|
```

In header fields, `|` and `\` must be escaped (`\|`, `\\`) and newlines
must not appear.  The extension is a space separated list of `key=value`
pairs.  In a value, `\`, `=` and newline must be escaped (`\\`, `\=`,
`\n`); a literal `|` is also escaped.  The number of extension pairs must
not change because of value content, and one event produces one line.

### 4.3 Shared cleaning

All three sinks must produce their text through `notchlog/sanitize.py`.
There is one truncation routine; sinks do not implement their own.

## 5. Truncation

### 5.1 Byte limits

Each sink has a byte budget for the encoded line (syslog 8192, JSONL
16384, CEF 4096).

### 5.2 UTF-8 boundary

When a line is longer than its budget it is cut.  The cut must fall on a
UTF-8 code point boundary, so the result is always valid UTF-8.

### 5.3 Structural integrity

A truncation marker (default `...`) indicates that data was dropped.  The
marker must be appended *after* the cut and must not consume escapes or
closing delimiters that were already produced.  In particular, a truncated
syslog structured data element keeps a balanced closing `]`, and a
truncated CEF extension does not end in the middle of an escape sequence.
The truncation point must never leave a partially written escape such as a
lone trailing `\`.

## 6. Record separation

### 6.1 Untrusted fields

`msg` and `actor` come from user input.  No value in them — including
`\n`, `\r`, `]`, `\`, `=`, `|` — may cause one event to appear as more
than one record in any sink.

## 7. Field mapping

### 7.1 Severity

`severity` is normalised to one of the labels in §3.1.  Syslog uses the
RFC 5424 numeric code, CEF uses the 0–10 scale.

### 7.2 Extra

Everything that is not a core field goes into the single `extra` field.
When a sink writes `extra` into a JSON document, it is encoded as one
object under the `extra` key.  It is never expanded into sibling
top-level keys, and it never shadows a core key.  Case variants such as
`Extra` or `EXTRA` are not core field names.

## 8. Composition

### 8.4 Single cleaning path

`debug` events use the same cleaning, whitelisting and escaping path as
the other three event types.  No event type bypasses `sanitize.py` or the
schema whitelist.
