# Client registration

Clients are registered in `data/clients.json` and loaded by the application at
startup. Each registration carries a stable `client_id`, a `type`, a list of
`redirect_uris`, and the list of `scopes` the client may request.

## 1. Client types

| type | description |
|---|---|
| `confidential` | server-side client that can keep a secret; authenticates at the token endpoint. |
| `public` | client that cannot keep a secret (browser or native); must use PKCE. |
| `device` | constrained device client that completes an out-of-band authorization flow. |

### 1.3 Only `device` clients may skip the PKCE challenge

A client registered with type `device` is the only client type permitted to
complete an authorization request **without** a `code_challenge`. For every
other type — `public` and `confidential` alike — a missing challenge is
subject to the rules in `pkce.md` §1.2, and a `public` client in particular
must always present one.

The type recorded in the registration is the single source of truth for this
decision. Any component that needs to know whether a challenge is mandatory
must consult the same registration-derived answer; it must not re-derive its
own rule from the type string in a way that can disagree with the registry.

## 2. Registration is authoritative for scope and redirect URI

The registered `scopes` and `redirect_uris` are the only values the endpoint
will accept (modulo RFC 3986 normalization of redirect URIs, and the wildcard
rules in `authorize.md` §2.1). Requesting a scope, or naming a redirect URI,
that is not covered by the registration is an error.
