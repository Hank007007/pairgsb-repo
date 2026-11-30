# RP identifiers and origins

Each tenant is registered under one DNS domain (the *registered domain*). The
WebAuthn relying-party identifier (`rp_id`) reported by the browser SDK must be
grounded in that domain, and the origin that produced the ceremony must be
grounded in the rp id.

All comparisons in this document are ASCII case-insensitive. A single trailing
dot on a host name is ignored. Empty values never match anything.

## 2.1 RP identifier matching

Given an `rp_id` and the tenant's registered domain, the rp id is accepted when
one of the following holds:

- it is exactly equal to the registered domain;
- it ends with the registered domain and the character immediately preceding
  that suffix is a dot (`.`, the DNS label separator).

Nothing else is a match. In particular, a string that merely *ends with* the
same characters without a label boundary is a different domain.

For a tenant registered under `example.com`:

| rp_id                 | accepted |
| --------------------- | -------- |
| `example.com`         | yes      |
| `login.example.com`   | yes      |
| `a.login.example.com` | yes      |
| `evil-example.com`    | no       |
| `example.com.evil.net`| no       |
| `com`                 | no       |
| `example.co`          | no       |
| empty string          | no       |

The label-boundary rule is the same one used for DNS subdomain containment and
must be applied consistently everywhere a host or rp id is compared.

## 2.2 Normalisation

Before comparison, both sides are lower-cased and a single trailing dot is
removed. A leading dot in the registered domain is not meaningful and is
ignored. Inputs that are empty after normalisation do not match. No other
rewriting (punycode conversion, wildcard expansion, port stripping) is
performed.

## 2.3 Origin validation

An origin is supplied as a URL string of the form
`scheme://host[:port]`. It is acceptable for an `rp_id` when all of the
following hold:

- the scheme is `https` (case-insensitive);
- the host matches the rp id under the rule in §2.1, with the rp id playing the
  role of the registered domain;
- the port, if present, does not take part in the decision. Any port is
  allowed, including non-default ports such as `8443`;
- any path, query or fragment does not take part in the decision.

`http`, `ws`, `wss`, `file` and every other scheme are rejected even when the
host matches. An origin whose host is not a label-boundary match for the rp id
is rejected. A value that cannot be parsed as an absolute URL with a host is
rejected.

Examples for `rp_id = example.com`:

| origin                          | accepted |
| ------------------------------- | -------- |
| `https://example.com`           | yes      |
| `https://login.example.com`     | yes      |
| `https://example.com:8443`      | yes      |
| `https://login.example.com:8443`| yes      |
| `http://login.example.com`      | no       |
| `http://example.com`            | no       |
| `https://evil-example.com`      | no       |
| `https://example.com.evil.net`  | no       |
| `https://example.com.evil.net`  | no       |

## 2.4 Registration request binding

A registration request carries the rp id and origin that the browser used.
The tenant configuration is authoritative:

- the request rp id must satisfy §2.1 against the tenant's registered rp id;
- the request origin must satisfy §2.3 against the tenant's registered rp id;
- the credential is recorded under the tenant's configured rp id, never under
  a caller-supplied value that merely happens to be inside the tenant's domain.

A request that fails either check is rejected before anything is written. No
record may be created for a domain the tenant does not own.

## 2.5 Credential identity

A credential is identified by the pair `(rp_id, credential_id)`. The same
`credential_id` value registered under two different rp ids denotes two
independent records, and each lookup is scoped to one rp id. A lookup that
supplies an rp id different from the record's rp id does not see that record.
