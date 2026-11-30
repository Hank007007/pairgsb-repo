# Incidents

Post-incident notes kept against the service. Each entry records what happened
and which part of the service should have prevented it.

## Incident 1 — phishing domain captured registrations

A look-alike site at `evil-example.com` walked users through a registration
ceremony and posted the result to the service. The credential was recorded, and
its rp id was the look-alike domain rather than the tenant's own domain. The
tenant later found credentials in its inventory that it had never issued.

Prevention belongs to the rp-id and origin checks and to request binding: a
tenant must only record credentials for the domain it is configured for.

## Incident 2 — credential id collision across tenants

A `credential_id` was registered under tenant A. A later lookup during tenant
B's session found A's record because lookup considered only the credential id.
An assertion made for A was then accepted in B's session.

Prevention belongs to the registry's identity model: a credential is identified
by `(rp_id, credential_id)`, and a lookup must be scoped to the rp id of the
session.

## Incident 3 — counter regression accepted

An attacker replayed an assertion with a lower counter while the same key was
in use on a second device. The service treated the assertion as a normal login;
nothing marked the credential as suspect, and the lower value was written back.
The duplicate use was discovered only afterwards.

Prevention belongs to the counter comparison and to the assertion path actually
using it, including persisting the outcome and refusing the login when the
counter goes backwards.
