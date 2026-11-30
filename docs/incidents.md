# Incidents

Post-mortems that fed the rules in the other documents. Each entry is kept
short on purpose; the durable output of an incident is the rule it produced.

## 2024-11-04 — pepper rotation took down production

On the morning of the rotation every `km_prod_*` key began returning 401
within minutes of the new pepper being deployed. Rolling back the pepper
configuration restored service. Root cause: the verifier derived the digest
with the currently active pepper instead of the pepper version recorded on
each record, so a single configuration change re-keyed every digest at once.

Rule it produced: a record is verified with the pepper version it was minted
under (`docs/rotation.md` §4.5). Retiring a version is a deliberate act with a
distinct reason code, not a side effect of activating a new one.

## 2025-02-17 — leaked key kept working for six hours

A key was found in a public repository, revoked through the control panel, and
the operator confirmed the revoke call returned success. Requests carrying the
key kept being accepted for roughly six hours; only a rolling restart of
keymint made them stop. Root cause: the per-process record cache was never
invalidated by revocation, and the verifier did not consult the tenant epoch
that the revoke path bumped.

Rule it produced: revocation is visible to the next verify in the same process
(`docs/rotation.md` §4.6). Restarting is not part of any recovery procedure.

## 2025-06-09 — read-only key reached the export endpoint

A tenant key minted with `read:orders` was used successfully against the
tenant's export endpoint, which requires `read:orders:admin`. Root cause: the
scope matcher used a string-prefix test, so `read:orders` was treated as a
prefix grant covering everything below it, and wildcard grants were honoured
without checking whether the wildcard had been registered.

Rule it produced: scopes match segment by segment and exactly; the only
wildcard is a registered trailing `*` (`docs/verification.md` §3.5). A
read-only credential must not be one string comparison away from an admin path.
