# Design notes

This document describes the intended behaviour of `boundarylatch` and how the
pieces fit together. It is descriptive, not a implementation guide: the
normative rules live in `docs/upload-intake.md` and `docs/tenant-limits.md`.

## Request flow

1. The HTTP handler identifies the tenant from the request context/header and
   resolves that tenant's quota from configuration.
2. The `Content-Type` header yields the multipart boundary. The body stream is
   handed to the framing reader.
3. The framing reader walks the body once, in order. For each part it yields
   the part headers and a streaming body. Form fields are consumed and
   counted; file parts are passed to storage.
4. Storage writes the blob and computes its digest. Only after the blob is
   complete does the service write a metadata record.
5. The download endpoint reads the metadata record, opens the blob, and sets
   response headers from server-derived values.

## Framing model

The reader is a small state machine over a buffered stream:

- **preamble** — skipped until the opening delimiter line;
- **part headers** — read up to the blank line, bounded in size;
- **part body** — decoded lazily as the caller reads, stopping only at a
  delimiter that satisfies the line-boundary grammar;
- **after body** — the delimiter line is consumed and the next state is
  either "next part" or "closing delimiter seen".

The important property is that the reader never scans for the raw boundary
token as a substring. It scans for a token *at a line start* and checks the
byte immediately after the token. Bytes that merely resemble a delimiter
remain part data. Because buffering is bounded (a small read buffer plus at
most a delimiter's worth of look-behind), a multi-gigabyte part does not
become a multi-gigabyte allocation.

A part body is "complete" at the delimiter that follows it; the caller need
not read to EOF before moving on.

## Quota model

Quotas are resolved before any part is framed: defaults from the service
configuration, field-by-field overrides from the tenant entry. The framing
reader receives concrete values and enforces them as bytes arrive:
part count when a part is opened, per-part size while its body is read, total
size while file-part bodies are read. Exceeding any limit is an error, not a
truncation.

Anything limit-like in the request itself (headers, query, form fields) is
informational only and must not alter enforcement.

## Naming and storage model

The client-suggested filename is a hint. It is decoded from its wire form and
then normalised to a single, confined path component: no separators, no dot
segments, no control characters, no leading dots, no surrounding whitespace,
never empty. Only then is it combined with the tenant directory, and the
assembled path is checked to stay inside that directory.

Two uploads that suggest the same name must both survive. Storage therefore
derives a unique key per stored blob instead of using the suggested name
verbatim, and metadata records the key that was actually used.

A blob becomes visible to metadata only after it is fully written; a failed
write leaves neither a metadata record nor a partial blob behind.

## Content type model

The part's `Content-Type` is a client hint. The authoritative type is
determined server-side from the stored bytes and restricted to a fixed set of
inert types; everything else is served as `application/octet-stream`. At
download time the response headers are built from stored, server-derived
values and escaped so that no stored name can break the header block.
