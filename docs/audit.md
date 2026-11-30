# Audit

Every decision made by the authorization endpoint produces exactly one audit
record. A record is one JSON object on its own line.

## Required fields

| field | meaning |
|---|---|
| `action` | always `authorize` for this endpoint |
| `client_id` | the client the request named (or `null` when unknown) |
| `decision` | the outcome: `granted`, `consent_required`, `login_required`, `invalid_redirect_uri`, `invalid_pkce`, `invalid_scope`, `unknown_client`, … |
| `granted` | boolean: whether an authorization code was issued on this request |
| `user_id` | the authenticated user, when one is known |
| `ts` | the time the decision was recorded |
| `trace_id` | a correlation id for the request |

## What must not appear

The audit line must not contain the authorization code, or any other live
credential, in plain text. The code is a bearer credential until redeemed;
writing it into the audit trail turns the log into a second copy of the
secret. If a record needs to reference the code it does so by an opaque
identifier that is not the code itself, or it omits the code entirely.
