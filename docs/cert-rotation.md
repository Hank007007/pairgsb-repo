# leafcustody certificate lifecycle

This document describes the behaviour leafcustody must exhibit. It is
normative: implementations are expected to match it, and conformance is judged
against the observable behaviour described here rather than against any
particular internal structure.

## 1. Identities

### 1.1 Workload identity

Every workload has exactly one DNS identity, carried in the subject
alternative name extension of its leaf certificate. The common name mirrors
the first SAN for operator convenience but is not authoritative; peers must
read identities from the SAN extension.

Leaf certificates are valid for both server and client authentication so the
same identity can be used in either direction of a connection.

### 1.2 Lifetime

Leaves are short-lived. A leaf's lifetime is set at issue time and is
independent of the CA lifetime. The CA certificate must outlive every leaf it
signs.

## 2. SAN whitelist

The CA refuses to sign a leaf whose SAN set is not fully permitted by the
cluster whitelist.

### 2.1 Pattern forms

A whitelist entry is either an exact DNS name (`payments.corp.internal`) or a
wildcard pattern of the form `*.` followed by a DNS suffix
(`*.corp.internal`). No other use of `*` is defined.

### 2.2 Matching semantics

- An exact entry matches exactly one name, compared case-insensitively on
  the whole name.
- A wildcard entry `*.<suffix>` matches a name only when the name has exactly
  one label in place of the wildcard and that label is non-empty. That is,
  the remainder of the name after that single label must be exactly
  `<suffix>`.
- Matching is on whole labels. A name that merely ends with the same
  characters as the suffix but is not separated from it by a label boundary
  is not a match.
- Deeper nesting is not covered by a wildcard entry. A name with two or more
  labels where the pattern has one wildcard label is a non-match even though
  its textual suffix coincides with the pattern suffix.
- Every SAN in a request must be permitted. A request with at least one
  non-permitted SAN is rejected as a whole; individual names are never
  silently dropped.

The whitelist is consulted on every issue, including issues performed by the
renewal daemon. A renewal is subject to the same rules as the initial issue.

## 3. Renewal

### 3.1 Renewal deadline and publication

A renewal must complete before the certificate currently in use expires.
Concretely:

- The daemon renews when the working certificate enters its renewal window,
  i.e. when the remaining lifetime is at most the configured lead time.
- When a replacement has been obtained, the certificate handle used for new
  handshakes is switched to the replacement atomically. There must be no
  interval in which a caller of the current-certificate accessor observes the
  superseded certificate after the replacement has been obtained, and no
  interval in which it observes a partially constructed value.
- The switch publishes a fully populated handle: leaf certificate chain and
  matching private key are available together. A reader never has to reach
  for the filesystem to complete a handshake.
- Connections already established with the previous certificate are not
  terminated by the renewal. Handshakes started after the switch use the new
  certificate.

### 3.2 Failure handling

Renewal can fail (CA unavailable, identity no longer permitted, storage
error). Failures must not turn into a hot loop:

- After a failed attempt the daemon waits before trying again, and the wait
  grows with consecutive failures up to a ceiling.
- A failure does not discard the certificate currently in use; the daemon
  keeps serving with it for as long as it remains valid.
- The daemon must not keep presenting an expired certificate indefinitely
  while retrying in a tight loop. Once the working certificate is expired,
  retries remain paced by the backoff rather than attempted on every loop
  iteration.

### 3.3 Persistence

The replacement is persisted to the material directory so that a restarted
process starts from the freshest material. Persisted material is replaced
atomically: a reader never observes a truncated or half-written file, and the
certificate and key on disk always correspond to each other.

## 4. Peer authentication

### 4.1 Chain validation

A peer is trusted only if its chain terminates in the internal CA
certificate. Chain validation uses the CA certificate as the trust anchor and
applies the usual validity-period, key-usage and signature checks. A
certificate signed by any other CA is rejected, including a certificate that
is otherwise well-formed and whose names match the whitelist.

### 4.2 Pinning

In addition to chain validation, the cluster pins public keys. A pin is the
SHA-256 digest of the DER-encoded SubjectPublicKeyInfo of a certificate,
compared as lowercase hexadecimal.

### 4.3 What is pinned

The pin set identifies the issuing CA, not individual leaves:

- The distributed pin set is built from the public key of the CA certificate
  that signs cluster leaves.
- Verification compares the fingerprint of the issuing CA certificate found
  in the peer's chain against the pin set. The peer leaf's own key is not part
  of the pin set, because leaves rotate constantly while the CA does not.
- When the cluster rotates its CA, operators distribute the new CA's pin.
  During a rotation window both the old and new CA pins may be present.
  Peers whose chain validates under either CA and whose CA fingerprint is
  pinned are accepted.

A peer that passes chain validation but whose issuing CA fingerprint is not in
the pin set is rejected. Pinning narrows trust; it never replaces chain
validation.

## 5. Transport configuration

### 5.1 Client side

The client speaks mTLS and:

- validates the server certificate chain against the internal CA trust
  anchor pool, using the expected server name for name checks (§4.1 and
  §2.2 apply);
- requires the server's issuing CA fingerprint to be pinned (§4.3);
- presents its own leaf certificate in response to the server's certificate
  request.

Chain validation is a property of the TLS handshake path itself. A client
configuration that leaves verification to a separate helper is acceptable
only if that helper is actually invoked during the handshake and its failure
aborts the connection.

### 5.2 Server side

The server requires a client certificate and validates its chain against the
internal CA. An unauthenticated client is refused during the handshake.

### 5.3 Rotation without disconnection

Existing connections continue on the certificate material they were
established with. Renewal changes the material used for new handshakes; it
does not force existing connections to renegotiate or close.

## 6. Operational properties

- Certificate material is written with restricted permissions: the private
  key is not world readable.
- The daemon is safe for concurrent use by the connection handlers that read
  the current certificate.
- Logging is advisory and must not be required for correctness.
