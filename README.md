# meshca

`meshca` is the CSR-signing half of the internal service mesh: the piece that
sits behind the workload API and turns a workload's certificate signing
request into a short-lived X.509 SVID for mTLS.

```
workload ──(attested selectors + CSR)──▶ meshca ──▶ X.509 SVID
```

## Pipeline

1. **Registry lookup** — the workload's attested selectors resolve to exactly
   one registration entry. The entry names the SPIFFE ID the workload owns and
   the DNS names it may present.
2. **CSR validation** — the CSR is parsed, its self-signature and key type are
   checked, and everything the CSR *asks for* is compared against what the
   entry authorises.
3. **Identity resolution** — the SPIFFE ID and DNS SANs to issue for are read
   off the registration entry.
4. **Signing** — the certificate is built with the mesh's key usage, extended
   key usage, SAN layout and lifetime rules.

The normative description of each step lives in `docs/`:

- [`docs/registration.md`](docs/registration.md) — selectors, matching and
  what a registration entry authorises.
- [`docs/svid-issuance.md`](docs/svid-issuance.md) — everything the signer
  decides.
- [`docs/design.md`](docs/design.md) — module boundaries, data flow and
  invariants.
- [`docs/incident-reports.md`](docs/incident-reports.md) — two production
  incidents that shaped the rules.

## Layout

```
meshca/
  api.py        MeshCA facade: issue()
  registry.py   selector matching against registration entries
  identity.py   entry -> identity (SPIFFE ID, DNS SANs)
  csr.py        CSR parsing and validation
  signer.py     certificate construction and signing
  store.py      registration entries and trust domains
  selectors.py  selector grammar
  spiffe.py     SPIFFE ID parsing
  policy.py     TTL constants
  ttl.py        lifetime computation
  errors.py     exception hierarchy
tests/
  helpers.py
  test_registry.py
  test_issuance.py
```

## Quick start

```python
from meshca.api import IssuanceRequest, MeshCA
from meshca.store import RegistrationEntry, Registry
from meshca.signer import Signer, SignerConfig

registry = Registry()
registry.add_entry(
    RegistrationEntry.create(
        entry_id="ledger",
        selectors=("k8s:ns=payments", "k8s:sa=ledger"),
        spiffe_id="spiffe://example.org/payments/ledger",
        dns_names=("ledger.payments.svc",),
        ttl_seconds=600,
    )
)

# `ca_key` and `ca_cert` are the signing key and its certificate.
signer = Signer(ca_key, ca_cert, SignerConfig(trust_domain="example.org"))
meshca = MeshCA(registry, signer)

svid = meshca.issue(
    IssuanceRequest(
        csr_der=csr_der,
        selectors=("k8s:ns=payments", "k8s:sa=ledger"),
        spiffe_id="spiffe://example.org/payments/ledger",
        dns_names=("ledger.payments.svc",),
    )
)
```

## Tests

```
python -m pytest -q -p no:cacheprovider
```

Runtime dependencies are the standard library plus `cryptography`; the test
suite adds `pytest`.

## Error model

Every exception derives from `meshca.errors.MeshcaError` and carries a stable
`code`:

| code | raised by | meaning |
|---|---|---|
| `no_match` | `registry.match` | no registration entry applies |
| `ambiguous_match` | `registry.match` | several entries apply with equal specificity |
| `invalid_entry` | `RegistrationEntry.create` | malformed stored entry |
| `csr_malformed` | `csr.parse_csr` | bytes are not a CSR |
| `csr_bad_signature` | `csr.validate_csr` | CSR self-signature does not verify |
| `csr_unsupported_key` | `csr.validate_csr` | key type is not issued |
| `csr_unrequested_extension` | `csr.validate_csr` | CSR carries an extension the entry did not authorise |
| `untrusted_identity` | `identity.resolve_identity` | requested SPIFFE ID is outside the entry |
| `dns_name_not_allowed` | `identity.resolve_identity` | requested DNS name is outside the entry |
| `ttl_out_of_range` | `ttl.effective_ttl` | requested lifetime is not signable |
| `issuance_error` | `signer.Signer` | the signer cannot fulfil the request |
