# Consent and re-authentication

The consent screen asks the user to approve a client's access to a set of
scopes. Re-authentication asks the user to log in again before the flow may
continue. Both are *interactions*; the endpoint must be able to decide whether
an interaction is needed without rendering anything.

## 1. Consent records

### 2.2 A record covers a scope set only when it contains all of it

Consent is recorded per `(user, client)` as the set of scopes the user has
approved over time. When a new request arrives:

- if **every** requested scope is already in the stored set, no consent screen
  is needed;
- if **any** requested scope is not in the stored set, the consent screen is
  needed.

A non-empty intersection between the request and the record is not sufficient
to skip the prompt: the user has not yet agreed to the scopes outside the
intersection.

When the user approves a request, the newly approved scopes are **merged**
into the stored set. Previously approved scopes are retained; they are not
replaced by the scopes of the latest request. Consent is cumulative for a
given user and client.

## 2. Interaction control

### 2.4 `prompt=none`

When the request carries `prompt=none`, the endpoint must not render any
interaction. If completing the request would require an interaction, the
endpoint redirects back to the (already validated) redirect URI with an
`error` response instead of a code:

- `error=login_required` when login or re-authentication is needed;
- `error=consent_required` when consent is needed.

The `state` value is included on these error redirects. A `prompt=none`
request never returns an HTML form.

Other `prompt` values (`login`, `consent`) force the corresponding
interaction even when it might otherwise be unnecessary.

### 2.6 `max_age`

`max_age` bounds how old the user's authentication may be for the request to
proceed without re-authentication. The age is the number of seconds between
the session's authentication time and now. If `max_age` is present and the
authentication is older than `max_age` seconds, the request requires
re-authentication, exactly as `prompt=login` would. The authentication time
is a real instant and must be compared as one; a failure to compute the age
must not be treated as "age is zero".

`max_age=0` therefore always requires re-authentication.

When re-authentication is required and `prompt=none` is set, the response is
`error=login_required` rather than a redirect to the login page, per 2.4.
When re-authentication is required without `prompt=none`, the user is sent to
login and returns to the authorization request afterwards.
