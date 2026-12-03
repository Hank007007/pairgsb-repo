# Incident reports

Two incidents recorded against this resource server. They are kept here as
background for operators and reviewers; the normative behavior lives in
`token-validation.md` and `dpop-verification.md`.

## INC-2317 — token from another client accepted

**Reported:** a partner reported that a token issued to their own service
account could be used against a customer's account. The customer's application
was signing its own DPoP proofs, and the requests were reaching the resource
handler.

**What we know:** the customer's access token and the partner's proof were both
individually valid. The proof named an `htu` on the same host, and the request
it was attached to was served. The token's `cnf` claim named the key the token
had been issued to; the proof was made with a different key.

**Expected behavior going forward:** the proof key and the token must be tied
together at verification time. The relevant rules are `dpop-verification.md`
§3.3, §3.4 and §4, together with `token-validation.md` §4.1.

## INC-2402 — rotation left the service rejecting every new token

**Reported:** during a scheduled key rotation the authorization server published
a new signing key and began issuing tokens with its `kid`. From that moment,
every token signed with the new key was rejected with `invalid_token`, while
tokens signed before the rotation kept working until they expired. Support saw
a steady stream of `kid` lookups failing.

**What we know:** the key set was served from cache and the cache had not yet
reached its normal lifetime when rotation happened. Tokens bearing the new
`kid` were arriving before the cache expired. Restarting the service resolved
the incident, because a restart forced a fresh fetch.

**Expected behavior going forward:** an unknown `kid` is a signal to refresh the
key set rather than a terminal error. See `token-validation.md` §2.1 and §5.3.

## INC-2419 — duplicated proof reached the handler twice

**Reported:** a client retried a request after a timeout. Both attempts arrived
with the same `jti`, and both were admitted. The downstream operation ran
twice.

**What we know:** the two requests were processed concurrently by different
workers. Each saw the proof as unexpired; each recorded it after some work had
already been scheduled.

**Expected behavior going forward:** replay consumption is atomic and scoped to
the proof key, with retention tied to the proof's own validity window. See
`dpop-verification.md` §3.4.
