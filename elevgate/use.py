"""Resource-side enforcement: can this beneficiary use this action now?"""

from __future__ import annotations

from dataclasses import dataclass

_DECISIONS: dict[tuple, "Decision"] = {}


@dataclass
class Decision:
    allowed: bool
    reason: str

    def __bool__(self) -> bool:
        return self.allowed


def clear_cache() -> None:
    """Drop remembered decisions (used by tests and on restart)."""
    _DECISIONS.clear()


def check_use(grant_book, grant_id: str, action: str, *, now=None) -> Decision:
    """Decide whether ``action`` may be performed under ``grant_id``.

    The answer for a grant and action pair is remembered so that repeated
    enforcement calls are answered without repeating the work. A restart of
    the resource side drops the remembered answers.
    """
    key = (grant_id, action)
    if key in _DECISIONS:
        return _DECISIONS[key]

    if grant_book.is_revoked(grant_id):
        return Decision(False, "revoked")

    grant = grant_book.get(grant_id)
    if action not in grant.scope:
        return Decision(False, "out_of_scope")

    decision = Decision(True, "ok")
    _DECISIONS[key] = decision

    if grant_book.audit is not None:
        grant_book.audit.record(
            "grant.used",
            actor="resource",
            grant_id=grant_id,
            request_id=grant.request_id,
            detail={"action": action},
        )
    return decision
