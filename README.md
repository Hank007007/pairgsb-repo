# chainmint

Internal RFC 8693 token exchange service. A calling service presents its own
access token as the *subject token* and receives a new token that is addressed
only to a named downstream service, carries a narrowed scope, and records the
delegation hop in its `act` claim.

The behavioural contract lives in [`docs/exchange.md`](docs/exchange.md);
sections referenced below (§4 audience, §5 scope, §6 delegation, §7 cache) are
the normative ones.

## Layout

```
chainmint/
  models.py     request/response/config data types and the error type
  tokens.py     token minting, signing and introspection
  verify.py     token, audience and delegation-chain checks
  scopes.py     scope parsing, merging, narrowing and subset checks
  cache.py      introspection cache and revocation list
  exchange.py   the exchange flow and `act` construction
  __main__.py   small end-to-end demo
docs/
  exchange.md   design notes
tests/
  ...           pytest suite
```

## Running

No third-party runtime dependencies; Python 3.10+ and pytest are enough.

```
python -m pytest -q -p no:cacheprovider
python -m chainmint
```

## Example

```python
from chainmint import ExchangeConfig, ExchangeRequest, ExchangeService
from chainmint.cache import IntrospectionCache, RevocationList
from chainmint.tokens import TokenInspector, TokenSigner

signer = TokenSigner(b"demo-key")
revocations = RevocationList()
inspector = TokenInspector(signer, revocations)
service = ExchangeService(
    ExchangeConfig(),
    signer,
    inspector,
    IntrospectionCache(60),
    revocations,
)

response = service.handle_exchange(
    ExchangeRequest(
        subject_token=subject_token,
        requested_audience="svc-b",
        requested_scopes=["db:read:orders"],
    )
)
print(response.scope, response.act)
```

## Testing notes

The suite uses a deterministic clock (`tests/helpers.py`) so token expiry and
cache windows are exercised without sleeping. Tests cover the successful paths:
single hop exchange, issuing a token that records the actor, audience
normalisation helpers, scope normalisation, and cache TTL behaviour.
