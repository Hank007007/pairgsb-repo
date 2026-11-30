# consentloom

consentloom is the authorization-endpoint core of our internal OAuth 2.1
authorization server. It handles `GET/POST /authorize`: resolving the client,
validating the redirect URI, validating the requested scope, enforcing PKCE,
deciding between an immediate grant, a consent screen and a re-authentication
round trip, minting the authorization code, and writing one audit line per
decision.

The token endpoint and the login middleware are outside this repository. The
middleware runs in front of the endpoint and hands it an authenticated
session; the code store the endpoint writes to is shared with the token
endpoint through `consentloom.grants`.

## Layout

```
consentloom/
  authorize.py   — the /authorize handler
  clients.py     — client registry, redirect-URI matching
  pkce.py        — PKCE challenge checks
  consent.py     — consent records and prompting decisions
  grants.py      — scope parsing, authorization-code issuance
  sessions.py    — login-session hand-off helpers
  audit.py       — one-line-per-decision audit trail
  cli.py         — small command-line runner
data/
  clients.json   — sample client registry
  consents.json  — sample consent records
docs/
  authorize.md   — authorization endpoint requirements
  pkce.md        — PKCE requirements
  consent.md     — consent and re-authentication requirements
  clients.md     — client registration requirements
  audit.md       — audit-trail requirements
tests/           — pytest suite
```

## Running

```
python -m pytest -q -p no:cacheprovider
python -m consentloom.cli --help
```

Only the Python standard library and pytest are used.

## Specifications

`docs/` is the source of truth for what the endpoint must do. The four
requirement documents (`authorize.md`, `pkce.md`, `consent.md`,
`clients.md`) and `audit.md` describe required behaviour; read them before
changing the endpoint.
