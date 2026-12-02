# incident-reports — authorization endpoint

Two incident reports are relevant to the authorization endpoint. Both are
included because their root causes are in the same area and both influenced
the rules in `docs/authorize-spec.md` and `docs/redirect-uri.md`.

## IR-2024-07 — authorization code disclosure via lax redirect matching

**Severity:** high
**Status:** closed
**Component:** authorization endpoint, redirect URI validation

### Timeline

- The client `atlas-web` had a single registered redirect URI,
  `https://app.example.com/cb`.
- During an integration test, an engineer used
  `https://app.example.com/cb-preview` as the redirect target. The request was
  accepted and an authorization code was delivered to `cb-preview`.
- `cb-preview` was served by a shared preview host that logged full request
  URLs. Authorization codes and `state` values appeared in those logs.
- A code from the preview host was redeemed at the token endpoint within its
  lifetime. The redeeming request presented the correct `client_id` but the
  token endpoint did not bind the code to the original `redirect_uri`, so the
  exchange succeeded.
- The affected user session was revoked. Codes issued in the window were
  invalidated.

### Root cause

1. The redirect URI comparison used a string-prefix test rather than exact
   equality. A registered suffix was treated as a prefix, so any URI that
   started with the registered URI matched. `cb` and `cb-preview` are distinct
   endpoints; the comparison should have failed.
2. The token endpoint did not require the redeeming request to repeat the
   `redirect_uri` that was used when the code was issued. Binding the code to
   `client_id`, `redirect_uri`, and the PKCE verifier digest would have caught
   the disclosure even after the code left the intended host.

### Corrective rules

- `docs/redirect-uri.md` §2.1 and §2.2 require exact string equality and
  forbid prefix, suffix, and sub-path matching.
- `docs/authorize-spec.md` §3.1 requires an untrusted redirect target to
  produce a JSON error to the user agent with no redirect at all.
- The token endpoint must validate the redirect URI and PKCE verifier bound to
  the code (`docs/token-spec.md`).

### Lesson

Never treat a registered redirect URI as a namespace. A registered URI names
one endpoint.

## IR-2025-02 — consent screen bypassed across scope escalation

**Severity:** medium
**Status:** closed
**Component:** authorization endpoint, consent evaluation

### Timeline

- The client `notesync` requested `scope=profile` on first login. The user
  approved. A consent record for `notesync` and that user was stored.
- The client later requested `scope=profile offline_access` for a background
  sync feature.
- The server saw that a consent record existed for this client and user,
  skipped the consent screen, and issued a code carrying `offline_access`.
- The user had never seen a prompt asking for offline access. The resulting
  refresh token remained valid until a manual revocation two weeks later.

### Root cause

The consent decision asked only "has this client been approved by this user
before?" rather than "does the approved scope set cover the requested scope
set?" Once any approval existed, later and wider scope requests were treated as
already approved.

A second issue was observed during the review: when `prompt=none` was used
with a fresh browser that had no session, the server rendered the consent page
instead of failing. Interactive pages in a silent flow break the client's
expectation and, in that particular implementation, leaked the requested
scopes into a page rendered without an authenticated identity.

### Corrective rules

- `docs/authorize-spec.md` §7.3: a consent record covers a request only when
  every requested scope was previously approved. A wider request requires the
  consent screen again.
- `docs/authorize-spec.md` §6.3: `offline_access` is never implied and must be
  approved explicitly.
- `docs/authorize-spec.md` §7.1: `prompt=none` never renders a page. Missing
  session yields `login_required`; insufficient consent yields
  `consent_required`.

### Lesson

Consent is a decision about a scope set, not a boolean about a client.
