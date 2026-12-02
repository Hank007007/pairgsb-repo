# fmtward template specification

This document defines the behaviour every fmtward release must provide. It is
normative: where the code and this document disagree, this document wins.

## 1. Scope

fmtward turns a notification template written by a tenant administrator into a
plain-text body (email or SMS). Rendering is a pure function of the template
text and the context supplied by the notification service, except for the
cache described in §8.

A *template* is text. A *context* is a mapping from field roots to mappings of
values. A *field path* is a dotted key such as `user.name` that is resolved
against the context.

## 2. Template syntax

### 2.1 Placeholders

A template is a sequence of literal characters and placeholders.

- A placeholder opens with a single `{` and closes with the next `}`.
- The text between the braces, ignoring leading and trailing spaces, is a
  field path (§3). It is not an expression: no indexing, no calls, no
  attribute chaining beyond the dotted path, no format specifier, no
  conversion flag.
- `{{` is an escape for a literal `{`. It is not a placeholder.
- `}}` is an escape for a literal `}`. It is not a placeholder.
- A single `}` that is not part of `}}` is a syntax error.
- A `{` with no closing `}` is a syntax error.
- A `{` before the closing `}` of the current placeholder (for example
  `{a{b}}`) is a syntax error.
- An empty placeholder `{}` or a placeholder containing only spaces is a
  syntax error.
- Escaped braces are resolved while the template is parsed. The parser output
  therefore contains literal braces already; escapes are not a rendering-time
  concern.

A template that violates any rule above must be rejected before any field is
resolved, and the rejection must surface to the caller of `render()` as a
`TemplateSyntaxError`.

Examples of valid placeholders: `{user.name}`, `{ order.total }`,
`{tenant.support_email}`.

Examples that must be rejected: `{user.name}}}`, `{{{user.name}}`,
`{user.{name}}`, `{}`, `{user.name`, `user.name}`.

## 3. Field paths

### 3.1 Allowed syntax

A field path is one to three segments joined by `.`:

```
path    := segment [ "." segment [ "." segment ] ]
segment := ASCII letter, followed by ASCII letters, digits or "_"
```

Consequences:

- Only the 26 ASCII letters are legal as the first character of a segment.
- No leading or trailing dot, no empty segment (`user..name`).
- No subscript syntax: `links[0]`, `order.items[1]` are not field paths.
- No dunder or underscore-leading segments: `user.__class__`,
  `user.__dict__`, `user._token` are not field paths.
- No calls or format specifiers: `user.name!r`, `order.total:.2f` are not
  field paths.
- Paths longer than three segments or longer than 64 characters are not field
  paths.

A path that is not well formed is rejected with `InvalidFieldError`.

### 3.2 Resolution

A well-formed path is resolved against the context one segment at a time.

- Every intermediate value must be a mapping; the final value may be any
  value.
- Resolution never falls back to Python attribute access. Object attributes,
  methods and class metadata are not template data.
- If a segment is absent from its mapping, rendering fails with
  `InvalidFieldError`.

### 3.3 Value conversion

A resolved value is converted to text as follows:

- `None` becomes the empty string.
- Every other value becomes `str(value)`.

The converted text is inserted verbatim; it is not interpreted (§4.3).

### 3.4 Path whitelist

In addition to the syntax rules in §3.1, only the following complete paths
are available to templates. The whitelist is exhaustive: a path whose root
appears below is **not** available unless the whole path appears below.

| Path | Meaning |
|---|---|
| `user.name` | Recipient display name |
| `user.email` | Recipient email address |
| `user.first_name` | Recipient given name |
| `user.locale` | Recipient locale tag |
| `order.id` | Internal order identifier |
| `order.number` | Customer-facing order number |
| `order.total` | Order total, preformatted |
| `order.currency` | ISO 4217 currency code |
| `tenant.name` | Tenant display name |
| `tenant.support_email` | Tenant support address |
| `branding.signature` | Tenant email signature |
| `links.verify_url` | Account verification URL |
| `links.unsubscribe_url` | Unsubscribe URL |

Any other path, including a deeper path under a whitelisted root such as
`user.token` or `order.secret`, is rejected with `InvalidFieldError` — both
when validated directly and when it appears in a template.

Every `{field}` placeholder in a template must pass both §3.1 and §3.4 before
its value is read. A violation aborts the whole render; no partial body is
returned.

## 4. Rendering

### 4.1 Output

`render()` returns the concatenation of:

- literal text from the template, with escapes resolved per §2.1;
- the converted value of each placeholder, in template order.

### 4.2 Errors

Syntax errors, field errors and budget errors (§5) are raised from
`render()`. Callers such as the email channel receive them unchanged; they
are not swallowed and do not produce a partial body.

### 4.3 Substituted text is final

Rendering performs exactly one substitution pass over the template.

Text that comes from a field value — including text containing `{` or `}` —
is literal output. It must never be parsed as a template, expanded, or
otherwise interpreted, even if it looks like a placeholder. The same holds
for escaped literal braces from the template.

## 5. Limits

### 5.1 Template input

The template text is stored and parsed as given. Templates are tenant-authored
and are limited by the console, not by fmtward's rendering budget.

### 5.2 Output budget

The rendered body, measured as UTF-8 encoded bytes, must not exceed
`MAX_OUTPUT_BYTES` (4096). The check applies to the **rendered body**, not to
the template source. A small template that resolves to a large value is over
budget and must be rejected with `OutputTooLargeError`.

The check is performed after the single rendering pass of §4.3 and before the
body is returned or cached.

## 6. Errors

All errors derive from `FmtwardError`:

| Error | Raised for |
|---|---|
| `TemplateSyntaxError` | malformed template text (§2.1) |
| `InvalidFieldError` | unknown, malformed or non-whitelisted field path (§3) |
| `OutputTooLargeError` | rendered body over budget (§5.2) |

`TemplateSyntaxError`, `InvalidFieldError` and `OutputTooLargeError` also
subclass `ValueError` so that callers that already handle bad input keep
working.

## 7. Delivery channels

`fmtward.channels.email.send(tenant_id, template, context)` renders the
template for a tenant and returns the body. It delegates to the cache in §8.
Its signature is stable.

## 8. Caching

### 8.1 Cache key

Rendered bodies may be cached. A cached body is only valid for the exact
inputs that produced it. The cache key must therefore be derived from:

- the template text;
- the tenant identity;
- the context that affects the output.

Two renders that differ in any of these must not share a cache entry. In
particular, two tenants that use identical template text but supply different
contexts must each receive the body produced from their own context.

### 8.2 Lifetime

The cache lives for the process lifetime. `fmtward.store.clear()` drops every
entry, which is primarily useful in tests and after a tenant is deleted.

### 8.3 Failures

Only successful renders are cached. An error raised while rendering is not
stored and is raised to the caller on every attempt.
