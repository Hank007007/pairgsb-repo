# Upload intake specification

This document defines how `boundarylatch` accepts a `multipart/form-data`
request body and turns it into parts that can be validated, named, and
stored. It is normative: an implementation is expected to reject a request
whenever the body cannot be interpreted according to these rules.

The companion document `docs/tenant-limits.md` defines per-tenant quota
values, storage naming, and download behaviour.

## 1. Scope

A request to the upload endpoint carries exactly one `multipart/form-data`
body. The body is a stream; the intake layer MUST be able to process bodies
that are larger than the memory budget of the process. It MUST NOT require
the whole body, or a whole file part, to be buffered before it can make a
decision.

The intake layer is the only parser between the client and the storage
layer. Downstream components receive parts that have already been framed,
measured, and named; there is no second parser that can recover from a
framing mistake made here.

## 2. Body framing

### 2.1 Overall structure

A multipart body consists of:

1. an optional preamble,
2. one or more parts, each introduced by a delimiter line,
3. a closing delimiter line,
4. an optional epilogue.

The opening delimiter of a part is the two characters `--` followed by the
boundary value from the `Content-Type` header. The closing delimiter is the
same sequence followed by two additional hyphens.

The boundary value is taken from the `boundary` parameter of the request
`Content-Type` header. It is a token of 1 to 70 characters. A request
without a usable boundary parameter is malformed and MUST be rejected with
a client error.

### 2.2 Part headers

Each part begins with a header block terminated by an empty line. Header
field names are case-insensitive. The header block of a part is limited to
64 KiB; exceeding that limit is a malformed body. A part MUST carry a
`Content-Disposition` header; a part without one MUST be rejected.

A part with `Content-Disposition: form-data; name="..."` and no filename is
a form field. A part with a filename parameter is a file part. Form fields
are consumed and counted like file parts; they are not stored as blobs.

### 2.3 Delimiter lines

The delimiter is not an arbitrary byte sequence that may appear anywhere in
the body. A delimiter is recognised only when all of the following hold:

- it starts at the beginning of a line, meaning either at the very start of
  the body or immediately after a CRLF sequence, and
- the boundary token is matched in full: the bytes following it are either
  CRLF (another part follows) or `--` (the closing delimiter), and
- the boundary value is not a prefix of some longer token at that position.

Consequently:

- `--<boundary>` in the middle of a part body, with no CRLF immediately
  before it, is ordinary part data and MUST NOT end the part;
- `--<boundary>xyz` is ordinary part data because the token is not followed
  by CRLF or `--`, and MUST NOT end the part;
- `\r\n--<boundary>xx` is ordinary part data because the boundary value is
  only a prefix of a longer token, and MUST NOT end the part;
- a byte sequence that is exactly CRLF + `--` + boundary + CRLF does end the
  part. Clients are responsible for choosing a boundary that does not occur
  in their data; a sequence that satisfies the delimiter grammar is a
  delimiter by definition.

The CRLF that precedes a delimiter belongs to the delimiter, not to the
part body. The CRLF that follows a delimiter belongs to the delimiter line
and is not part of the following part.

A part whose body ends at a delimiter is complete even when the closing
delimiter has not yet been seen. After the closing delimiter, any epilogue
is ignored.

### 2.4 Trailing data

A body that ends before a closing delimiter is malformed and MUST be
rejected. Bytes after the closing delimiter are ignored.

### 2.5 Size and count limits at framing time

The framing layer enforces three limits supplied by the caller:

| limit | unit | meaning |
|---|---|---|
| max parts | count | total number of parts in the body, form fields included |
| max part size | bytes | decoded size of any single part body |
| max total size | bytes | sum of the decoded sizes of all stored file parts |

A limit value of zero means "use the tenant's resolved limit"; the framing
layer itself is configured with concrete values before the first part is
read. When a limit is exceeded the framing layer MUST stop reading and
return a specific error identifying which limit was crossed; it MUST NOT
silently truncate a part or skip the rest of the body and continue.

Size accounting is over decoded bytes, not over bytes including headers or
delimiter overhead. Form fields count toward the part count but not toward
the total stored size.

## 3. Part metadata

### 3.1 Content-Disposition

The `Content-Disposition` header of a part is parsed as a disposition type
followed by semicolon-separated parameters. Parameter values may be quoted;
quoted values use backslash escaping. Duplicate parameters are malformed.

The `name` parameter identifies a form field. The `filename` parameter
supplies a suggested file name. Both are untrusted client input and are
only hints; storage naming is governed by `docs/tenant-limits.md` §6.

### 3.2 RFC 2231 encoded filename

A parameter name ending in `*` carries an extended value encoded according
to RFC 2231. For file names the form is:

```
filename*=charset'language'percent-encoded-value
```

The intake layer MUST:

1. split the value at the first two apostrophes into charset, language, and
   encoded value;
2. accept `UTF-8` and `US-ASCII` charsets (case-insensitive) and reject any
   other charset with a client error;
3. percent-decode the encoded value, treating a malformed escape as a client
   error rather than passing it through;
4. prefer the extended parameter over a plain `filename` parameter when
   both are present, because the extended form preserves non-ASCII names;
5. pass the decoded value through the naming rules in
   `docs/tenant-limits.md` §6.1 before it is used for storage.

The decoded value is still untrusted: decoding is a representation change,
not a safety check. A decoded value may contain path separators, dot
segments, NUL bytes, or control characters, and MUST be normalised exactly
like a plain `filename` value.

### 3.3 Content-Type of a part

The `Content-Type` header on a part is a client hint. It may be recorded as
received for diagnostics, but it is not authoritative for storage: the type
served on download is determined by the service from the blob bytes, under
`docs/tenant-limits.md` §7.1.

## 4. Errors

Framing and metadata errors are reported to the client with a 4xx status:

| condition | status |
|---|---|
| missing or unusable boundary, unparseable headers, malformed body, undecodable `filename*` | 400 |
| part count, part size, or total size limit exceeded | 413 |
| unsupported charset in `filename*` | 415 |

The error body is a short human-readable message. Internal details such as
filesystem paths are not included.
