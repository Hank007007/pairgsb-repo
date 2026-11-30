# sigilpin

Passkey (WebAuthn) credential registration and assertion validation for the
company's unified login. The browser SDK hands already-decoded structures to
sigilpin; sigilpin records credentials, decides whether an assertion may pass
for a tenant, and guards against replay and cloned authenticators. Signature
verification itself is delegated to an injected verifier callback (an HSM in
production, a fake in tests).

## Layout

```
sigilpin/
  scoping.py    rp id and origin checks
  registry.py   SQLite-backed credential store with an in-process cache
  counter.py    signature counter comparison
  policy.py     tenant policy, UV and backup-flag consistency
  service.py    finish_registration / finish_authentication entry points
  audit.py      audit record construction
docs/           behaviour specification
fixtures/       sample registration and assertion structures
demo/           end-to-end walkthrough of the fixtures
tests/          pytest suite
```

## Specification

The behaviour is defined by the documents under `docs/`:

- `docs/rp-scoping.md` — rp identifier matching, origin validation, request
  binding, credential identity.
- `docs/assertion.md` — counter rules, replay and clone handling, suspension,
  UV policy, signature verification, backup flags.
- `docs/registry.md` — storage layout, uniqueness, lookup, tombstones,
  suspension, no private key material.
- `docs/audit.md` — audit fields and redaction.
- `docs/incidents.md` — prior incidents and where prevention belongs.

## Running

```bash
python -m pip install -r requirements.txt
python -m pytest -q -p no:cacheprovider
python demo/flow_demo.py
```

Only the standard library plus `pytest` is required.
