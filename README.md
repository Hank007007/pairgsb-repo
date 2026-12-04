# actchain

`actchain` is the platform's internal token exchange service. Automation
principals present a subject token (their own credential) together with an
actor token (the principal on whose behalf they are acting) and receive a
narrower, short-lived access token. The issued token carries an `act` claim
that records the delegation chain so that downstream services can attribute
every call.

The implementation follows the shape of RFC 8693 (OAuth 2.0 Token Exchange)
and the platform profile in [`docs/exchange-profile.md`](docs/exchange-profile.md).

## Layout

```
exchangectl/        service implementation
  request.py        exchange request parsing
  verify.py         presented-token validation
  scope.py          scope parsing and narrowing
  policy.py         per-client delegation policies and reload version
  issue.py          claim assembly and signing
  service.py        exchange orchestration and result cache
  store.py          replay identifiers and expiry bookkeeping
  jwtutil.py        compact JWS helpers (HS256)
  keyring.py        static key table
keys/keys.json      issuer signing secrets and the service signing key
policies/policies.json  delegation policies for known clients
tests/              pytest suite
docs/               profile, policy semantics, incident reports, design notes
```

## Running

```
python -m pytest -q -p no:cacheprovider
```

Only the standard library and `pytest` are required.

## Usage

```python
from exchangectl.policy import PolicyStore
from exchangectl.service import ExchangeService

service = ExchangeService(policies=PolicyStore())
result = service.exchange(
    "deploy-bot",
    {
        "subject_token": "...",
        "subject_token_type": "urn:ietf:params:oauth:token-type:access_token",
        "actor_token": "...",
        "requested_scope": "build:read deploy:write",
        "audience": "https://build.internal",
        "requested_ttl": 300,
    },
)
print(result.access_token, result.scope, result.expires_in)
```

`ExchangeService.exchange(client_id, payload)` is the public entry point; it
returns an `ExchangeResult` or raises one of the exceptions in
`exchangectl.errors`.
