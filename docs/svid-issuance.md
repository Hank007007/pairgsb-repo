# SVID issuance

Normative. This document covers the signing side: what goes into the
certificate and what bounds the signer enforces. Section numbers are stable
and are referenced from code comments and incident reports.

## 1. The SVID

An SVID is a short-lived X.509 leaf certificate whose subject public key comes
from the workload's CSR and whose identity comes from the matched registration
entry (`registration.md` §4, §5).

## 2. Lifetime

### 2.1 Ceiling

No SVID may be valid for longer than **24 hours**, whatever any entry, any
request field or any signer configuration says. A configured maximum above 24
hours is a configuration error; the ceiling itself cannot be raised.

### 2.2 Default and per-entry override

The lifetime of an SVID is determined in this order:

1. The matched entry's `ttl_seconds`, when set, overrides the global default.
2. Otherwise the global default applies (one hour).
3. A request MAY ask for a shorter lifetime than the entry grants. It MUST
   NOT be able to extend the lifetime past the entry's override or the global
   default, whichever applies.

Whichever path is taken, the result is clamped to the §2.1 ceiling. A lifetime
below the operator-configured minimum (one minute) is out of range and the
request is rejected.

The lifetime that is applied to the certificate is the lifetime the service
reports on the issuance result; the two values MUST be equal.

### 2.3 Backdating

The signer MAY backdate `notBefore` by a small clock-skew allowance (no more
than five minutes). Backdating does not extend the lifetime: `notAfter` is
anchored to the intended issuance time plus the chosen lifetime.

## 3. Key and extensions

### 3.1 Subject public key

The certificate carries the public key from the CSR. The CSR's self-signature
MUST verify before that key is trusted.

### 3.2 Subject

The subject is implementation-defined. The identity is carried in the subject
alternative name (§4); relying parties MUST NOT read identity from the subject
distinguished name.

### 3.3 Key usage

The leaf's `keyUsage` is fixed by the signer:

- `digitalSignature` — set
- everything else — clear

The workload cannot influence key usage.

### 3.4 Extended key usage

An SVID is used for mutual TLS in both directions, so its `extendedKeyUsage`
MUST contain **both**:

- `id-kp-serverAuth`
- `id-kp-clientAuth`

Additional EKUs are not issued. A certificate with only one of the two is not
usable as an SVID: the workload can terminate mTLS but not initiate it, or
vice versa.

### 3.5 Basic constraints

`basicConstraints` MUST be present, critical, with `ca` false.

## 4. Subject alternative names

### 4.1 Layout

The SAN extension of an SVID carries:

- the SPIFFE ID as a **URI** (`uniformResourceIdentifier`), and
- each authorised DNS name as a **dNSName**.

Putting a SPIFFE ID into a `dNSName` produces a certificate that no SPIFFE
workload API client will recognise as an identity, and in practice leads
implementations to treat the identity string as a hostname. The two kinds of
SAN are not interchangeable.

There MUST be exactly one URI SAN, and it MUST be the entry's SPIFFE ID.

### 4.2 DNS SANs

The DNS SANs in the certificate are exactly the names resolved for the
identity: every name on the entry's allow-list, deduplicated, and nothing
else. The set is computed from the entry, not from the raw request.

### 4.3 No other SAN kinds

Email addresses, IP addresses, other-name entries and directory names are not
issued.

## 5. The CSR

### 5.1 The CSR contributes a public key

A CSR is a container for a public key plus a self-signature proving possession
of the matching private key. Everything else in it is advisory.

### 5.2 Proof of possession

The self-signature MUST verify over the certification request info, and the
key type MUST be one the signer issues (EC P-256/P-384/P-521, RSA 2048/3072).
Edwards-curve keys are not issued.

### 5.3 Requested extensions

A CSR may carry a `requestedExtensions` block. In this system the CSR never
gets to ask for certificate contents: the signer decides key usage, extended
key usage, basic constraints and SANs (§3, §4).

If the CSR carries any extension the entry has not authorised, the **whole
request** MUST be rejected. It is not enough to ignore the unrequested
extension and sign the rest: a client that put a SAN or a key usage in its CSR
believes it will get them, and a downstream component that trusts "the CSR was
accepted" may later be surprised. Rejection is the only safe answer, and the
check is on the CSR's requested extensions as a whole, not on a list of
extensions the implementation happens to recognise.

Recognised-but-unauthorised extensions include at least:

- `subjectAltName` / `issuerAltName`
- `keyUsage` / `extendedKeyUsage`
- `basicConstraints` / `nameConstraints` / `policyConstraints`
- `certificatePolicies`
- `authorityKeyIdentifier` / `subjectKeyIdentifier`
- `cRLDistributionPoints` / `freshestCRL`

Unknown extension OIDs are treated the same way: reject.

### 5.4 Nothing in the CSR widens authorisation

A SAN in the CSR does not add a DNS name to the allow-list. A requested
`spiffe_id` in the subject does not change the identity. See
`registration.md` §4.2 and §5.1.

## 6. Signing

### 6.1 Issuer

The certificate is signed by the mesh CA. The issuer name equals the CA
certificate's subject name.

### 6.2 Algorithm

The signature algorithm MUST be one of:

- ECDSA with SHA-256, SHA-384 or SHA-512 (matching the CA key's curve or
  stronger), or
- RSA with SHA-256, SHA-384 or SHA-512 and PKCS#1 v1.5 padding.

MD5 and SHA-1 are not used. The algorithm is chosen by the signer from its own
key; it is not taken from the request.

### 6.3 Chain

An issuance result carries the leaf followed by the signing certificate, so a
caller can present the full chain to a peer without a separate bundle lookup.
The chain MUST contain the certificate that actually signed the leaf.

### 6.4 Serial numbers

Serial numbers are positive, unique per issuer for the lifetime of the CA, and
at least 64 bits of entropy.

## 7. What the issuance result reports

The result of a successful issuance reports, at minimum:

- the leaf certificate and the chain,
- the SPIFFE ID that was signed,
- the DNS SANs that were signed,
- the lifetime that was applied,
- the `entry_id` the request resolved to.

Every reported value MUST be the value that is actually in the certificate.
