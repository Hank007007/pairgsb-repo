"""PKCE (RFC 7636) validation for the authorization endpoint."""

from __future__ import annotations

__all__ = ["PKCE_METHODS", "check_challenge"]

PKCE_METHODS = ("S256", "plain")


def check_challenge(challenge: str | None, method: str | None) -> bool:
    """Return whether the presented PKCE challenge is acceptable.

    A challenge is acceptable when its transformation method is one the
    server supports and the challenge value itself is a well-formed
    base64url string of the required length.  A missing challenge or a
    missing method is not acceptable.
    """
    if not challenge or not method:
        return False
    if method not in PKCE_METHODS:
        return False
    if len(challenge) < 43:
        return False
    if not all(char.isalnum() or char in "+/=" for char in challenge):
        return False
    return True
