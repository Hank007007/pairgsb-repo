"""Resource-side enforcement: can this beneficiary use this action now?"""

from __future__ import annotations

from dataclasses import dataclass

from . import clock
from .expiry import Window, is_open


@dataclass
class Decision:
    allowed: bool
    reason: str

    def __bool__(self) -> bool:
        return self.allowed


def clear_cache() -> None:
    """Retained for callers that used to clear the decision cache.

    Decisions are no longer cached across calls, so there is nothing to clear.
    """
    return None


def _record(
    grant_book, grant, action, allowed, reason, *, grant_id=None
) -> Decision:
    decision = Decision(allowed, reason)
    if grant_book.audit is not None:
        grant_book.audit.record(
            "grant.used",
            actor="resource",
            grant_id=grant.grant_id if grant is not None else grant_id,
            request_id=grant.request_id if grant is not None else None,
            detail={"action": action, "allowed": allowed, "reason": reason},
        )
    return decision


def check_use(grant_book, grant_id: str, action: str, *, now=None) -> Decision:
    """Decide whether ``action`` may be performed under ``grant_id``.

    The decision is made from current state on every call.
    """
    grant = grant_book.find(grant_id)
    if grant is None:
        return _record(
            grant_book, None, action, False, "unknown_grant", grant_id=grant_id
        )

    if grant.revoked:
        return _record(grant_book, grant, action, False, "revoked")

    moment = clock.utc_now() if now is None else clock.parse_datetime(now)
    start = clock.parse_datetime(grant.start_at)
    end = clock.parse_datetime(grant.end_at)
    if not is_open(Window(start=start, end=end), now=moment):
        reason = "not_yet_valid" if moment < start else "expired"
        return _record(grant_book, grant, action, False, reason)

    directory = grant_book.directory
    if not directory.is_active(grant.beneficiary):
        return _record(
            grant_book, grant, action, False, "beneficiary_no_longer_eligible"
        )

    if action not in grant.scope:
        return _record(grant_book, grant, action, False, "out_of_scope")

    return _record(grant_book, grant, action, True, "ok")
