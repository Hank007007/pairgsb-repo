# Incident reports

Two postmortems from the token exchange service, kept for reference. Names
and ticket identifiers are internal; the timeline details are abridged.

## INC-4417 — "the middle of the chain disappeared"

**Impact.** A scheduled deployment ran under a service account, but the
audit trail for the resulting token named only the service account. The
human operator who approved the run was not visible in the token's `act`
claim, and neither was the on-call engineer who had delegated to that
operator.

**Detection.** A downstream service that requires a full delegation chain
for privileged writes rejected a series of deployment calls. The callers
were legitimate, so the rejection was investigated as a false positive and
turned out to be a gap in what the exchanged token carried.

**What we saw.** Reproducing the exchange against staging produced a token
whose `act` claim was:

```json
{ "act": { "sub": "svc-deployer" } }
```

The actor token presented by the caller carried its own `act` claim, with
`{"sub": "oncall-engineer"}` nested under `{"sub": "release-approver"}`, but
none of that survived into the issued token. The chain was truncated to the
innermost principal.

**Root cause.** The issuance path constructed the `act` claim from the
actor's subject alone and did not consider the actor token's existing `act`
claim. There was also no limit on chain depth, so a chain that a downstream
service could not interpret had no defined failure mode.

**Follow-up.** Delegation history is expected to be preserved end to end,
with a documented depth ceiling. A downstream that needs the full history
should be able to rely on the chain being complete.

## INC-4492 — "the exchanged token outlived its parent"

**Impact.** A token issued by the exchange service remained valid for
roughly an hour after the credential it was derived from had expired. During
that window, a revoked CI credential could still be presented downstream in
the form of the exchanged token.

**Detection.** A routine credential-rotation job flagged a downstream call
made with an exchanged token twenty minutes after the source credential's
`exp`.

**What we saw.** The source credential had been minted with a short
lifetime — about ten minutes — as required for CI workloads. The exchanged
token, requested with the default lifetime, expired fifty minutes later.
Separately, the client's delegation policy set a `max_ttl` ceiling of five
minutes, which the issued token also exceeded.

**Root cause.** The issued `exp` was computed from the requested TTL alone.
Neither the subject token's expiry nor the client policy's `max_ttl` was
consulted.

**Follow-up.** An issued token must inherit the tighter of the request, the
subject credential, and the policy ceiling. The default request lifetime is
not an exemption.
