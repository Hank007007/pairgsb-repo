# Design notes

How this implementation is put together, and which invariants the structure
is meant to protect. Behavioural requirements live in `registration.md` and
`svid-issuance.md`; this file does not repeat them and deliberately says
nothing about how any particular rule should be implemented.

## 1. Boundaries

```
             ┌──────────────────────────────────────────────┐
 selectors ─▶│ api.MeshCA.issue                             │
             │                                              │
             │  registry.match ──▶ RegistrationEntry        │
             │  csr.parse_csr / csr.validate_csr ──▶ CSRRequest
             │  identity.resolve_identity ──▶ ResolvedIdentity
             │  policy.effective_ttl ──▶ timedelta          │
             │  signer.Signer.build_certificate ──▶ x509    │
             └──────────────────────────────────────────────┘
```

| module | owns | does not own |
|---|---|---|
| `store` | entries, trust domains, ordering | which entry applies |
| `selectors` | selector grammar | selector meaning |
| `spiffe` | SPIFFE ID grammar | whether an ID is authorised |
| `registry` | choosing one entry for a set of selectors | what the entry grants |
| `identity` | entry → identity (SPIFFE ID, DNS SANs) | certificate contents |
| `csr` | CSR parsing, key rules, requested-extension policy | identity, lifetime |
| `policy` | lifetime constants and arithmetic | who chose the lifetime |
| `signer` | certificate layout, extensions, signature | identity, authorisation |
| `api` | sequencing, result assembly | any of the above |

The split matters because each stage has one thing it is responsible for. A
stage that both authorises and signs makes a mistake in either role hard to
observe from the outside.

## 2. Data flow

`MeshCA.issue` builds no policy of its own. It threads four values through the
pipeline:

1. the matched `RegistrationEntry`,
2. the validated `CSRRequest` (public key plus whatever the CSR asked for),
3. the `ResolvedIdentity` (what the entry grants),
4. the `timedelta` lifetime.

`IssuedSVID` is assembled from those values, so a caller reading the result
sees what the pipeline decided rather than what the request said.

## 3. Invariants

- **Single source of identity.** The identity signed into the certificate and
  the identity reported on the result are the same object. Nothing downstream
  re-derives either from the request.
- **Closed allow-lists.** Both the SPIFFE ID and the DNS SAN set are closed:
  the entry grants a finite set, and a request can only select from it.
- **No ordering semantics.** `Registry` preserves insertion order for listing
  and admin purposes. Order is not an input to any decision.
- **Deterministic errors.** Each rejection path raises a `MeshcaError` with a
  stable `code` (see the README table). Callers branch on `code`, never on
  message text.
- **The signer is not a policy engine.** `Signer.build_certificate` takes an
  identity, a list of DNS names and a lifetime and signs exactly that. It
  does not consult the registry.

## 4. Determinism and testability

`MeshCA` accepts a `clock` callable so tests can pin issuance time.
`Signer` accepts the CA key and certificate directly, so a test can build a
throwaway CA (`tests/helpers.py`) without touching any global state.

## 5. Failure handling

- Registration problems surface as `RegistrationError`; CSR problems as
  `CSRValidationError`; anything the signer cannot do as `IssuanceError`.
- No path swallows an exception and continues with a partially-resolved
  identity.
- Partial results are not returned: `issue` either raises or returns an
  `IssuedSVID` whose fields describe the certificate that was signed.

## 6. What is intentionally out of scope

- Persistence: `Registry` is in-memory. A real deployment backs it with the
  registration API.
- Bundle distribution, rotation and revocation: the signer does not publish a
  bundle; this module only signs.
- Attestation: the selectors arrive already attested. This service does not
  decide what a workload *is*, only what it may be issued.
- Rate limiting, audit logging and metrics.
