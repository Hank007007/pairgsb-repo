# Naming rules

This document is the design reference for handle and email-domain identity
across foldlatch-ident. It states the expected behavior; it does not describe
any particular implementation.

## 1. Scope

Every surface that creates or looks up an account identity must agree on the
same answer for the same input:

- registration (`POST /v1/register`)
- invitations (`POST /v1/invites`)
- the account index used for conflict detection
- the historical backfill job (`cmd/backfill`)

"Same answer" means the same normalized form, the same validity decision, and
the same lookup key. A rule applied on one surface and skipped on another is a
contract violation even when each surface is internally consistent.

## 2. Handles

### 2.1 Shape

A handle is the local part of an account identity. It is stored with the
normalized form for display and indexed under a lookup key.

### 2.2 Normalization

Normalizing a handle means, collectively:

- Unicode NFKC normalization;
- full Unicode case folding (not simple lowercasing);
- removal of zero-width and other format characters.

Full case folding is required because lowercasing and case folding disagree on
several characters. For example, the German sharp s `ß` folds to `ss`, while
lowercasing leaves it as `ß`; the capital dotted I `İ` lowercases to `i` but
folds to `i` followed by a combining dot. Two handles that differ only in these
respects denote the same person.

### 2.3 Equivalence

Two handles that normalize to the same normalized form are the same handle.
Registration of the second must be rejected as a conflict, regardless of how
the two inputs were typed.

### 2.4 Order of operations

Normalization is applied in this order:

1. strip leading and trailing whitespace;
2. remove zero-width and other format characters;
3. apply full case folding;
4. apply NFKC.

The order matters. Case folding before NFKC means a compatibility character is
folded in its original form and then composed; NFKC before folding can leave a
character that only folds correctly after compatibility decomposition.

### 2.5 Validity

Validation runs on the handle as submitted. A handle is valid only if every
character it contains is allowed by §3.

## 3. Character rules

### 3.1 Rejected categories

A handle must be rejected if it contains any character in these Unicode
general categories or classes:

| Class | Meaning |
|---|---|
| `Cc` | control characters |
| `Cf` | format characters, including zero-width space, zero-width joiner, byte-order mark, and soft hyphen |
| `Zl` | line separator |
| `Zp` | paragraph separator |
| bidi controls | the explicit bidirectional control characters (LRM, RLM, LRE, RLE, PDF, LRO, RLO, LRI, RLI, FSI, PDI) |

Rejection applies to the submitted handle, not to its normalized form: a
format character that normalization would remove is still a reason to reject
the input.

### 3.2 Why format characters are rejected

Format characters are invisible in most user interfaces. A handle containing
one renders identically to a handle without it, so allowing them would let two
visually identical handles exist under different lookup keys.

## 4. Length and encoding

A handle is measured in runes and must be valid UTF-8. The maximum length is
declared by the service; inputs longer than that limit are rejected.

## 5. Email domains

### 5.1 Scope

Email-domain validation applies to the domain part of an email address
submitted at registration and at invitation time.

### 5.2 Format

An email address must contain exactly one `@`, with a non-empty local part and
a non-empty domain part.

### 5.3 Approved domains

Only domains on the partner allowlist are accepted. The decision must rest on
the whole domain, not on a substring or suffix of it.

### 5.4 Comparison

Domain comparison follows these steps:

1. trim surrounding whitespace;
2. remove a single trailing dot;
3. convert the domain to its A-label (punycode) form using IDNA lookup
   processing, so that `例え.jp` and `xn--r8jz45g.jp` compare equal;
4. compare the resulting A-label against each allowlist entry, which is
   canonicalized the same way, using a label-boundary match.

Consequences:

- with `partner.com` on the allowlist, `user@partner.com` is accepted;
- `user@partner.com.` is accepted (one trailing dot is removed first);
- `user@notpartner.com` is rejected, because `notpartner.com` is not
  `partner.com` and does not end at a label boundary;
- `user@sub.partner.com` is rejected unless that exact name is on the list;
  the rule is whole-name equality after canonicalization, not subtree
  membership.

## 6. Invitations

### 6.1 Same rules as registration

An invitation carries an email address and an optional proposed handle. Both
are subject to exactly the same rules as registration:

- the proposed handle is validated against §3 and §2.5;
- the proposed handle is checked against §7;
- the email address is validated against §5.

An invitation must never accept an identity that registration would reject.

### 6.2 Stored form

The normalized email stored with an invitation must be produced by the same
normalization path used at registration. A second normalization routine that
only lowercases or only trims is not acceptable.

## 7. Reserved names

### 7.1 List

A fixed list of operational and impersonation-sensitive names is reserved.
The list is defined by the service, not by this document.

### 7.2 Matching

Reserved-name matching is performed on the normalized key (§2.2–§2.4), never
on the raw input. The check must therefore catch inputs that differ from a
reserved word only by compatibility forms, case, or removable format
characters. For example, with `admin` reserved, the full-width form
`ＡＤＭＩＮ`, the combining-dot form `ADMİN`, and the zero-width-padded form
`ad<U+200B>min` must all be treated as reserved.

Because full case folding can move a mark out of a precomposed character
(`İ` folds to `i` followed by a combining dot), the normalized key for
`ADMİN` differs from `admin` by that combining mark. Reserved-name comparison
is therefore made insensitive to combining marks as well: the key is compared
with combining marks removed. This applies only to reserved-name matching; the
index key itself keeps the marks produced by normalization.

## 8. Validation outcomes

| Outcome | Meaning |
|---|---|
| accepted | all rules pass |
| conflict | the normalized handle already exists |
| invalid | a character, length, or encoding rule failed |
| reserved | the normalized handle is on the reserved list |
| domain not allowed | the email domain is not on the allowlist |

`invalid`, `reserved`, and `domain not allowed` are client errors and are
reported as HTTP 422. `conflict` is reported as HTTP 409.

## 9. Lookup keys

### 9.1 Form

The index key for an account identity is:

```
normalized-local-part @ A-label-domain
```

The domain component uses the same canonicalization as §5.4, including
trailing-dot removal and IDNA conversion.

### 9.2 Stability

The key for a given identity must be stable over time, across process
restarts, and across every code path that writes it. A maintenance job that
rewrites keys must produce byte-identical keys to the live service. Running
such a job twice must not change any key.

### 9.3 Single source of truth

There must be exactly one normalization procedure. Copies of the procedure kept
in maintenance tooling, test fixtures, or migration scripts are a hazard: they
drift, and a rewrite then silently changes live keys. Maintenance tooling must
call the shared implementation.

## 10. Examples

The following pairs denote the same identity and must normalize to the same
key:

- `Straße` and `STRASSE`
- `İstanbul` and `i̇stanbul`

The following are rejected on every entry point when `admin` is reserved:

- `ＡＤＭＩＮ` (full-width)
- `ADMİN` (capital dotted I)
- `ad<U+200B>min` (zero-width space after `ad`)
