"""Login-session helpers.

The login middleware in front of ``/authorize`` is responsible for
authenticating the user.  It hands the authorization endpoint an opaque
session describing *who* is logged in and *when* they authenticated.  This
module turns the middleware hand-off into a :class:`Session` and exposes
the age of that authentication.
"""

from __future__ import annotations

import base64
import json
import time
from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Mapping

__all__ = ["SESSION_HEADER", "Session", "auth_age", "current_session"]

SESSION_HEADER = "X-Consentloom-Session"
COOKIE_NAME = "cl_session"


@dataclass(frozen=True)
class Session:
    """The authenticated user handed over by the login middleware.

    ``auth_time`` is the instant of the most recent successful
    authentication, as an ISO-8601 UTC timestamp string
    (for example ``"2026-11-30T12:00:00Z"``).
    """

    user_id: str
    auth_time: str


def _decode_session_payload(raw: str) -> dict | None:
    try:
        padded = raw + "=" * (-len(raw) % 4)
        decoded = base64.urlsafe_b64decode(padded.encode("ascii"))
        payload = json.loads(decoded.decode("utf-8"))
    except (ValueError, UnicodeError, json.JSONDecodeError):
        return None
    return payload if isinstance(payload, dict) else None


def current_session(headers: Mapping[str, str] | None) -> Session | None:
    """Return the session described by the inbound request headers.

    The login middleware publishes the session either as the
    ``X-Consentloom-Session`` header or as the ``cl_session`` cookie.  Both
    carry the same base64url-encoded JSON object with ``user_id`` and
    ``auth_time`` members.  Absent or malformed values yield ``None``.
    """
    if not headers:
        return None

    raw = headers.get(SESSION_HEADER) or headers.get(SESSION_HEADER.lower())

    if raw is None:
        cookie = headers.get("Cookie") or headers.get("cookie") or ""
        for part in cookie.split(";"):
            name, _, value = part.strip().partition("=")
            if name == COOKIE_NAME:
                raw = value
                break

    if not raw:
        return None

    payload = _decode_session_payload(raw)
    if payload is None:
        return None

    user_id = payload.get("user_id")
    auth_time = payload.get("auth_time")
    if not isinstance(user_id, str) or not isinstance(auth_time, str):
        return None
    return Session(user_id=user_id, auth_time=auth_time)


def auth_age(session: Session, now: float | None = None) -> float:
    """Return how many seconds ago the session authenticated."""
    now = time.time() if now is None else now
    text = session.auth_time.strip()
    if text.endswith(("Z", "z")):
        text = text[:-1] + "+00:00"
    instant = datetime.fromisoformat(text)
    if instant.tzinfo is None:
        instant = instant.replace(tzinfo=timezone.utc)
    return now - instant.timestamp()
