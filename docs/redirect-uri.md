# redirect-uri — registration and matching

This document is normative for how redirect URIs are registered and how a
`redirect_uri` request parameter is compared against them. It applies to the
authorization endpoint and to any other component that must recognize a
client redirect endpoint.

## §1 Purpose

A redirect URI comparison decides whether the authorization server may send a
user agent, an authorization code, or an error back to a client-controlled
location. A comparison that is too permissive turns the authorization endpoint
into an open redirector and leaks authorization codes. The rules below are
deliberately strict.

## §2 Matching rules

### §2.1 Exact string comparison

A request `redirect_uri` matches a registered redirect URI only when the two
strings are byte-for-byte equal after the request value has been decoded from
the query string.

There is no normalization. In particular:

- scheme and host case must match exactly as registered;
- a trailing slash matters;
- percent-encoding differences matter;
- a default port (`https://app.example.com:443/cb`) does not equal
  `https://app.example.com/cb`;
- a URI with a query string does not equal the same URI without one;
- a URI with a fragment NEVER matches any registered URI, because a registered
  redirect URI must not contain a fragment (§3.2).

### §2.2 No prefix, suffix, or sub-path matching

Comparison is equality, not containment.

- `https://app.example.com/cb-evil` does NOT match `https://app.example.com/cb`.
- `https://app.example.com/cb/extra` does NOT match `https://app.example.com/cb`.
- `https://app.example.com/c` does NOT match `https://app.example.com/cb`.
- `https://evil.example.com/https://app.example.com/cb` does NOT match.

No path-segment prefix rule, no trailing-slash tolerance, and no "starts with"
comparison is permitted.

### §2.3 Loopback port exception

The only deviation from §2.1 is the loopback redirect port exception, and it
is narrow:

1. The registered redirect URI must use the `http` scheme and a loopback host:
   `127.0.0.1`, `[::1]`, or `::1`.
2. The registered URI must not specify a port. (A registered
   `http://127.0.0.1:8080/cb` pins port 8080; the exception does not apply to
   it.)
3. The request URI must use the `http` scheme, the same loopback host as the
   registration, and the same path and query.
4. The request may specify any port, including none.

`localhost` is a host name, not a loopback address literal. It is not
equivalent to `127.0.0.1` and not equivalent to `::1`. The exception never
crosses between these names, and it never applies to `https` or to
non-loopback hosts.

Examples:

| registered | request | match |
| --- | --- | --- |
| `http://127.0.0.1/cb` | `http://127.0.0.1:8080/cb` | yes |
| `http://127.0.0.1/cb` | `http://127.0.0.1/cb` | yes |
| `http://127.0.0.1/cb` | `http://127.0.0.1:8080/cb/x` | no |
| `http://127.0.0.1/cb` | `http://localhost:8080/cb` | no |
| `http://127.0.0.1/cb` | `https://127.0.0.1:8080/cb` | no |
| `http://127.0.0.1:8080/cb` | `http://127.0.0.1:9999/cb` | no |
| `http://127.0.0.1:8080/cb` | `http://127.0.0.1:8080/cb` | yes |
| `http://[::1]/cb` | `http://[::1]:5000/cb` | yes |
| `http://[::1]/cb` | `http://127.0.0.1:5000/cb` | no |
| `https://app.example.com/cb` | `https://app.example.com:443/cb` | no |
| `https://app.example.com/cb` | `https://app.example.com/cb?x=1` | no |
| `https://app.example.com/cb` | `https://app.example.com/cb#frag` | no |

### §2.4 Case sensitivity

Scheme and host are compared case-sensitively as registered (§2.1). A
different case is a different string and therefore does not match under §2.1.
There is no hostname lowercasing step.

### §2.5 Sub-paths and sibling paths

Paths are not containers. `/cb` and `/cb-evil` are siblings, not parent and
child; `/cb` and `/cb/` are different strings. Only exact path equality (or the
§2.3 loopback exception, which keeps path equality) is acceptable.

### §2.6 Userinfo, fragments, and other components

- A registered redirect URI must not contain a fragment. Registration of a URI
  with a fragment is a configuration error.
- A request `redirect_uri` containing a fragment must not match anything.
- Userinfo in the authority (`https://user@app.example.com/cb`) is part of the
  string; under §2.1 it will only match an identically registered URI. Clients
  should not register userinfo.

## §3 Registration rules

### §3.1 Scheme

An authorization server that uses TLS must register only `https` URIs, except
for loopback (`http`) URIs intended for native applications.

### §3.2 Fragment and wildcards

A registered redirect URI must be a complete, absolute URI. It must not contain
a fragment, a wildcard character (`*`), or a pattern placeholder. Only
concrete strings are registered.

### §3.3 Uniqueness

A registered redirect URI is owned by exactly one client. The same exact URI
must not be registered to two clients.

### §3.4 Native applications

For native applications, §3.2 of the OAuth security best current practice is
followed: the client registers a loopback URI without a port and receives the
§2.3 exception, or registers a private-use URI scheme, which is compared
exactly per §2.1.

## §4 Failure handling

A failed match is handled under `docs/authorize-spec.md` §3.1: the server
returns a JSON error to the user agent and performs no redirect. The error
message must not disclose registered URIs, partial matches, or whether the
client exists.

## §5 Registration is not prefix matching

Repeating §2.2 for emphasis: registration of `https://app.example.com/cb`
never authorizes `https://app.example.com/cb-evil`, `https://app.example.com/cb/`,
`https://app.example.com/cb/anything`, or
`https://app.example.com/cb?redirect=https://evil.example.com`. See
`docs/incident-reports.md` IR-2024-07.
