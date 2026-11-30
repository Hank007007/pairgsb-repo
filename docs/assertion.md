# Assertion evaluation

An authentication assertion is evaluated against the credential record, the
tenant configuration, the signature counter carried by the assertion, and the
authenticator flags decoded by the browser SDK. Every rule below is mandatory;
any failure produces a rejection (never a success with warnings).

## 3.1 Signature counter comparison

Let `stored` be the counter saved on the credential record and `new` the counter
in the incoming assertion. The comparison is:

- `new > stored`: acceptable, and the record's counter becomes `new`;
- `stored == 0` and `new == 0`: acceptable, and the record's counter stays `0`.
  This is the common shape for platform authenticators that do not implement a
  counter. It is the only case in which equality is acceptable;
- `new == stored` in any other case: rejected as a replay;
- `new < stored`: rejected as a regression (a clone signal);
- a negative counter, or a value that is not an integer, is rejected.

## 3.2 Counter persistence

Every accepted assertion persists the new counter before the response is
returned. Consequently, replaying the same counter value on the next assertion
must be rejected by §3.1. An assertion path that reads the counter but never
writes it back leaves the credential permanently accepting the same value and
does not satisfy this section.

## 3.3 Counter regression means clone

A `new < stored` comparison is a clone signal. On that outcome:

- the credential is marked `suspended` in the registry;
- the current assertion is rejected;
- the suspended marker is persisted even though the assertion fails.

The stored counter is not decreased.

## 3.4 Suspended credentials

A credential whose record has `suspended` set is rejected on every subsequent
assertion, with a reason code other than `ok`. The rejection applies before any
success response is produced and regardless of UV, counter or signature
outcomes. A `suspended` credential can only be re-enabled by an out-of-band
administrative action; nothing in the assertion path clears the flag.

## 3.5 User verification policy

When the tenant configuration sets `require_uv = true`, an assertion with the UV
flag false or absent is rejected. When `require_uv` is false, the UV flag does
not by itself cause a rejection. The rule is read from configuration on every
assertion; it is not a property of the credential.

## 3.6 Signature verification

Signature verification is performed by the injected verifier callback. The
callback receives the credential record and the assertion request. It returns a
truthy value when the signature is valid and a falsy value when it is not, and
it may raise an exception instead of returning.

An assertion is accepted only when the callback returns truthy without raising.
If the callback raises, or returns falsy:

- the assertion is rejected with a signature error reason;
- the counter is not advanced;
- the credential is not modified;
- the response is a failure, never a success.

No exception from the verifier may be swallowed.

## 3.7 Backup flags consistency

`backup_eligible` and `backup_state` describe the credential. The two flags must
agree:

- `backup_eligible = true` requires `backup_state = true`;
- `backup_state = true` requires `backup_eligible = true`;
- `false/false` and `true/true` are consistent.

Any mismatch, in either direction, is a configuration error. The assertion (and
the registration that produced such a credential) is rejected, with a reason
code other than `ok`. The check is applied to the credential record, not only to
the incoming request.

## 3.8 Order of checks

An assertion may be rejected at the first failing check; later checks need not
run. A rejection must not advance the counter and must not produce a success
response. The audit trail records one outcome per assertion.
