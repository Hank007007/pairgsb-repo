# Delegation policy

Each client known to `actchain` is described by one delegation policy. The
policy is the service-side authority for what that client may obtain,
independent of what the client asks for.

## 1. Configuration

Policy entries live in `policies/policies.json`, keyed by `client_id`:

```json
{
  "deploy-bot": {
    "allowed_subject_issuers": ["https://ci.internal"],
    "allowed_audiences": ["https://build.internal", "https://deploy.internal"],
    "allowed_scopes": ["build:read", "deploy:write", "artifacts:read"],
    "max_ttl": 600,
    "require_actor": true
  }
}
```

| field | meaning |
|---|---|
| `allowed_subject_issuers` | issuers whose subject tokens this client may proxy |
| `allowed_audiences` | audiences the client may receive tokens for |
| `allowed_scopes` | scopes the client may be granted |
| `max_ttl` | hard ceiling, in seconds, on the issued token lifetime |
| `require_actor` | whether an actor token is mandatory |

An unknown `client_id` has no policy and cannot exchange.

## 2. Semantics

### 2.1 Subject issuer

A subject token whose `iss` is not in `allowed_subject_issuers` is rejected,
even if the issuer is otherwise trusted by the service. An empty list means
the client may proxy no issuer, not any issuer.

### 2.2 Audiences

The granted audience is the intersection of the requested audience with
`allowed_audiences`, as described in `exchange-profile.md` §6.1. A request
that names an audience outside the allowance is narrowed to the overlap; an
empty overlap is rejected.

### 2.3 Scopes

The granted scope never includes a scope outside `allowed_scopes`. A request
that asks for a scope the policy does not permit is narrowed, not widened.

### 2.4 Lifetime

`max_ttl` bounds the issued lifetime alongside the subject token's remaining
life (`exchange-profile.md` §5.1). It is a ceiling, not a default: a smaller
requested TTL is honoured.

### 2.5 Actor requirement

When `require_actor` is true, a request without an actor token is rejected.
When it is false, an actor token is optional and, if supplied, is validated
and used for narrowing and chain construction.

## 3. Reload

Policies may change while the service is running. Loading a new table
increments a version number. Every decision records the version that was in
force. A decision taken under an older version does not carry over into the
new version: results produced before a reload are not reused after it.

## 4. Audit

Each successful exchange records the client, subject, subject `jti`, actor
(if any), requested scope, granted scope, granted audience, and the policy
version. The audit record describes what was granted, which is the value
that also appears in the token.
