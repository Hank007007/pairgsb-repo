# Access Control

Authorization answers one question: may this calling identity read this
reference's secret?

## 3.1 The rule

A read is permitted **if and only if both** of the following hold:

1. the tenant named in the reference equals the calling identity's tenant
   (exact, case-sensitive comparison — see `ref-format.md` §2.5), **and**
2. the mount named in the reference is covered by the calling identity's granted
   mount list.

Granted mounts are a list of patterns, not a list of exact names. A pattern is
one of:

- a literal mount name, e.g. `apps/billing`;
- a single-star pattern, e.g. `apps/*`;
- a double-star pattern, e.g. `apps/**`.

The list may mix the three freely. Authorization is a union: any granted pattern
that covers the mount is sufficient.

## 3.3 Pattern matching and wildcard depth

Patterns are compared segment by segment against the reference's mount-and-path.
A mount in a reference always includes the path, because a grant is about what is
reachable below it.

- A **literal** pattern matches only the identical segment sequence. `apps/billing`
  covers `apps/billing` and nothing else — not `apps/billing/extra`, and not
  `apps/billingX`.
- `*` matches **exactly one** non-empty path segment. `apps/*` covers
  `apps/billing` (one segment in the star's place) but does **not** cover
  `apps/billing/extra`, does not cover `apps/billing/extra/more`, and does not
  cover a mount named `apps` itself.
- `**` matches **one or more** segments, at any depth. `apps/**` covers
  `apps/billing`, `apps/billing/extra`, and `apps/billing/extra/more`.
- A pattern of `apps` (no wildcard) covers only the mount literally named `apps`;
  it is not an implicit prefix and must not cover `apps/billing`.
- Patterns are anchored. A pattern that does not describe every segment of the
  target does not match a longer target by accident, and a target that is shorter
  than the pattern does not match by prefix. `apps/billing*` is not a pattern in
  this grammar and is treated as a literal that matches nothing useful; in
  practice an invalid pattern never grants.

Wildcards never cross a `/`. `*` is one segment, `**` is one or more segments,
and there is no implicit prefix or suffix matching anywhere.

The path portion of a reference participates in matching; a grant of
`apps/billing` covers the mount `apps/billing` including every path under it.

## 3.5 Denials

Every denial returns the **same** error code, `AccessDenied`. The message, code,
timing and any other observable detail must be identical whether the tenant
failed to match, the mount was not granted, or both. In particular the message
must not contain the tenant identifier, the mount, the caller's grant list, or
any phrase that distinguishes a tenant mismatch from a mount mismatch.

This uniformity is deliberate: a caller learns only "you may not read this",
never "this tenant exists but the mount does not" or the reverse. Callers that
need to troubleshoot access should consult the audit log, not the error.

## Ordering

Authorization runs on every read, including reads that will be served from cache.
A cached secret does not carry a cached permission: if a grant is revoked between
two reads, the second read must be denied even though the secret is still in the
cache. The read path therefore authorizes first and consults the cache second.
