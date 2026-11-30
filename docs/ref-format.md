# Reference Format

A reference names one secret. This document defines its syntax, how a parsed
reference is normalized, and how identifiers inside it are compared.

## 2.1 Grammar

```
vaultpin://<tenant>/<mount>/<path...>
```

- The scheme is `vaultpin`. Nothing else is accepted.
- `<tenant>` is a single segment. It matches `[a-z0-9-]+`. Uppercase letters,
  underscores, dots and percent-encoded characters are not permitted. Tenant
  identifiers are case-sensitive in every comparison (§2.5), so a tenant that
  fails this character check is invalid even before any comparison happens.
- `<mount>` is a single segment with the same `[a-z0-9-]+` character set and the
  same case-sensitivity.
- `<path...>` is one or more segments separated by `/`. Each segment:

  - must be non-empty;
  - must not be `.` or `..`;
  - may contain the unreserved characters plus a small set of safe punctuation,
    and `%` only as part of a valid percent-encoding.

  A reference has **at most 8 path segments**. The 9th segment makes the
  reference invalid.

The empty-tenant, empty-mount, and empty-path cases are all invalid. A trailing
slash after the path is not one of the accepted forms; splitting it produces an
empty final segment or an empty path segment, which §2.1 rejects.

References are rejected as a whole. A caller receives a parse error; no partial
result and no silent repair is produced.

## 2.3 Normalization

Normalization happens **before** any judgment about whether the reference is
valid, and the judgment in §2.1 is then applied to the normalized form.

1. Percent-encoded octets are decoded first. `%2e` is `.`, `%2e%2e` is `..`,
   `%2f` is `/`, and a percent-encoded letter is that letter. Decoding applies to
   the tenant, mount and every path segment.
2. If decoding fails (a malformed escape, a truncated escape, or a decoded byte
   sequence that is not valid UTF-8), the reference is invalid.
3. After decoding, the tenant and mount character rules and every path-segment
   rule are evaluated **again** on the decoded text. This second pass is
   mandatory: a segment such as `%2e%2e` decodes to `..` and must then be
   rejected, and an encoded `/` inside a segment must not be allowed to introduce
   a separator that the split never saw.

The second pass is not an alternative to the first. A reference is valid only if
it satisfies the rules when written literally *and* after decoding. Concretely,
`vaultpin://acme/apps/billing/../shared/x` is invalid because `..` is a forbidden
segment, and `vaultpin://acme/apps/billing/%2e%2e/shared/x` is invalid for the
same reason once the escape is decoded. Neither may reach authorization.

A double slash in the path (`apps//billing`) produces an empty segment and is
invalid.

Normalization does not collapse `..` against a preceding segment. There is no
"resolve the dot-dot and continue" behavior: any `..` segment is a rejection, not
a traversal to be resolved.

## 2.5 Tenant comparison

Tenant identifiers compare with exact, case-sensitive string equality. `Acme`
and `acme` are different tenants, and a reference whose tenant contains an
uppercase letter does not parse at all (§2.1). Implementations must use `===`
(and must not lowercase, trim, or otherwise fold the value) wherever a tenant is
compared or used to namespace a value.

## Errors

Parsing a reference that violates this document raises an error whose code is
`InvalidRef`. The message may say which rule failed, but must not echo secret
material — it only ever contains reference text, which the caller already
supplied.
