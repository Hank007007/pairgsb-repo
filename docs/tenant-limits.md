# Tenant limits and storage specification

This document defines per-tenant quota resolution, storage naming, metadata
records, and download behaviour. Framing rules are in
`docs/upload-intake.md`; this document assumes parts have already been
framed and measured correctly.

## 4. Quota resolution

### 4.1 Per-tenant overrides

Quota values come from the service configuration. A configuration contains
a set of defaults and an optional entry for each tenant:

- `DefaultParts` — maximum number of parts in one request.
- `DefaultPartSize` — maximum decoded size of one part, in bytes.
- `DefaultTotal` — maximum sum of stored file part sizes in one request, in
  bytes.

A tenant entry may override any subset of these three values. A missing or
zero override means "inherit the default for that field", not "no limit".
Resolution is per field: a tenant that overrides only the part size keeps
the default part count and total size.

An unknown tenant receives the defaults. Tenant identity is established by
the request context before the body is read; it is never inferred from body
content.

### 4.2 Configuration validity

Values are validated when configuration is loaded. A tenant entry may omit
any field; an omitted or zero override inherits the corresponding default.
A negative value is invalid. Defaults must be positive. Configuration that
fails validation prevents the service from starting.

### 4.3 Applying limits

Resolved limits are provided to the framing layer before the first part is
read. The part count limit counts every part, including form fields. The
part size limit applies to each part independently. The total size limit
applies to the accumulated size of stored file parts.

A limit is enforced as data arrives; the service must not accept a part
into storage and check afterwards.

### 4.4 Request-supplied limits are not trusted

Quota values are configurable per tenant, not per request. Any limit-like
value supplied by the client, whether in a header, a query parameter, a
form field, or a part header, MUST be ignored. The server's resolved limits
are the only limits that apply.

## 6. Storage naming

### 6.1 Name normalisation

The suggested file name from a part is untrusted. Before it is combined
with any path, it MUST be normalised so that the resulting storage key is a
single path component confined to the tenant's directory.

Normalisation requirements:

- Unicode is preserved; the name is not transliterated or case-folded.
- Path separators, both `/` and `\`, MUST NOT survive as separators.
- A name MUST NOT contain a NUL byte or any C0 control character.
- The name MUST NOT be `.` or `..`, and MUST NOT consist only of dots.
- Dot segments that could be interpreted as a parent reference MUST be
  removed, not merely renamed, so that the result cannot escape the tenant
  directory by any interpretation.
- Leading and trailing whitespace is removed.
- A leading dot is removed so that stored files are not hidden files and do
  not collide with directory entries.
- The result MUST be non-empty. If normalisation yields an empty string,
  the service substitutes a generated placeholder name.

The normalised name is still not a unique storage key; see §6.3.

### 6.2 Tenant directory

Each tenant has one directory below the blob root. The directory name is
derived from the tenant identifier by the service, not by the client. The
storage key for a blob is built from the tenant directory and the
normalised name. The final path MUST stay inside the tenant directory;
this is checked after the path is assembled, not only before.

### 6.3 Storage key uniqueness

Two uploads with the same suggested name MUST NOT overwrite one another.
The storage layer assigns each successful blob a distinct key, for example
by adding a generated suffix or a content-addressed component. The key
mapping is deterministic from the service's point of view but need not be
deducible by the client. The metadata record written for a blob refers to
the key that was actually used.

## 7. Metadata and download

### 7.1 Content type

The `Content-Type` supplied by the client for a part is a hint only and
MUST NOT be stored as the authoritative type. The service determines the
stored type by inspecting the blob bytes after they are written (content
sniffing). The resulting type MUST be one of a fixed allow-list of
download-safe types; anything else is stored and served as
`application/octet-stream`.

The allow-list covers common inert formats: `text/plain`, `image/png`,
`image/jpeg`, `image/gif`, `application/pdf`, `application/zip`, and
`application/octet-stream`. Types that a browser may render actively, such
as `text/html` or `image/svg+xml`, are never served as themselves.

### 7.2 Metadata record

A metadata record is written only for a blob that has been completely
written and measured. If writing the blob fails, no metadata record is
left behind, and no partially written blob remains. The record contains the
tenant, the storage key, the normalised name, the size, the digest of the
blob bytes, and the sniffed content type.

A metadata record MUST NOT point at a key whose blob is absent or
incomplete. Records are written after the blob is durable.

### 7.3 Download response headers

On download the service sets `Content-Disposition: attachment` with a
filename. The filename in the header is escaped so that quotes,
backslashes, and CR/LF characters cannot terminate the header or the
header block. Header values are built from the stored normalised name and
from the stored sniffed content type; client-supplied values are not used
at download time.
