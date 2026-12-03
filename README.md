# credparcel

A small, in-process credential lease proxy for internal services. Callers ask
for scopes by role; credparcel issues a time-bounded lease plus a credential,
and supports renewal, per-lease revocation, and bulk revocation by subject. An
in-memory cache fronts the backend to avoid repeated minting.

## Requirements

Python 3.10+ and `pytest`. No third-party runtime dependencies.

## Layout

```
credparcel/
  policy.py     role table, scope narrowing, TTL ceilings
  leases.py     Lease model, issue(), renew()
  store.py      in-memory lease storage
  revoke.py     revocation registry
  cache.py      credential cache
  backend.py    credential minting stand-in
  service.py    public façade
tests/          behavioural tests
docs/           lease-policy.md (normative) and design.md
```

## Running the tests

```
python -m pytest -q -p no:cacheprovider
```

## Usage

```python
from datetime import datetime, timedelta, timezone
from credparcel import Service

svc = Service()
now = datetime.now(timezone.utc)

lease = svc.issue(
    subject="billing-worker",
    role="reader",
    scopes=["read:invoices"],
    requested_ttl=timedelta(minutes=15),
    now=now,
)
cred = svc.resolve(lease.lease_id, now=now)

svc.renew(lease.lease_id, requested_ttl=timedelta(minutes=15), now=now)
svc.revoke_subject("billing-worker", now=now)
```

See `docs/lease-policy.md` for the behaviour callers may rely on.
