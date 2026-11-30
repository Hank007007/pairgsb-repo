# Audit records

Every authorization decision, allow or deny, produces exactly one audit
record. The record is a single line of JSON written to the audit stream
before the session is allowed to continue.

## A.1 Required fields

| field | content |
|---|---|
| `decision` | `"allow"` or `"deny"` |
| `reason` | a short stable token naming why the decision was reached |
| `host` | the host the policy belongs to |
| `key_id` | the certificate's key id |
| `serial` | the certificate serial, as an integer |
| `ca_key_id` | the key id of the CA that signed the presented certificate |
| `principal` | the principal that was matched, when one was |
| `local_account` | the local account the login maps to, when the login is allowed |

## A.2 What must not appear

The record must not contain the certificate blob, its base64 encoding, the
signature bytes, or the certified user public key. Audit logs name the
certificate by `(ca_key_id, serial)` and by key id; they never copy the
credential itself.

## A.3 One line per decision

Decisions are appended, never rewritten. A denied login records the same
fields as an allowed one, with `decision` set to `"deny"` and `reason`
naming the failing check. The serial recorded is the one from the parsed
certificate as an integer, so it agrees with the KRL's `(ca_key_id, serial)`
identity.
