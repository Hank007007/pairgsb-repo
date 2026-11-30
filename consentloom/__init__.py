"""consentloom — the authorization-endpoint core of the internal OAuth 2.1 server.

The package models the part of the server that handles ``/authorize``:
client lookup, redirect-URI validation, scope validation, PKCE checks,
consent and re-authentication decisions, authorization-code issuance and
the corresponding audit trail.
"""

__version__ = "0.1.0"

__all__ = ["__version__"]
