"""Principal matching."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class Caller:
    """The principal a request is made on behalf of."""

    kind: str = "anonymous"  # "aws", "service", "federated", "anonymous"
    arn: str | None = None
    service: str | None = None
    account: str | None = None

    @property
    def anonymous(self) -> bool:
        return self.kind == "anonymous"

    @property
    def identity(self) -> str | None:
        if self.kind == "service":
            return self.service
        if self.kind == "federated":
            return self.arn
        return self.arn


def _as_tuple(value) -> tuple:
    if value is None:
        return ()
    if isinstance(value, (list, tuple)):
        return tuple(value)
    return (value,)


def _caller_identifiers(caller: Caller) -> tuple:
    if caller.kind == "aws":
        identifiers = [value for value in (caller.arn, caller.account) if value]
        return tuple(identifiers)
    if caller.kind == "service":
        return (caller.service,) if caller.service else ()
    if caller.kind == "federated":
        return (caller.arn,) if caller.arn else ()
    return ()


def match_principal(principal, caller: Caller) -> bool:
    """Return whether the Principal block admits ``caller``."""
    if principal is None:
        return False
    if principal == "*":
        return True
    if isinstance(principal, str):
        return principal in _caller_identifiers(caller)
    if isinstance(principal, dict):
        identifiers = _caller_identifiers(caller)
        for key, entry in principal.items():
            kind = str(key).upper()
            if kind == "AWS" and caller.kind not in ("aws", "anonymous"):
                continue
            if kind == "SERVICE" and caller.kind != "service":
                continue
            if kind == "FEDERATED" and caller.kind != "federated":
                continue
            if caller.kind != "anonymous" and "*" in _as_tuple(entry):
                return True
            for value in _as_tuple(entry):
                if value in identifiers:
                    return True
        return False
    return False


def match_not_principal(not_principal, caller: Caller) -> bool:
    """Return whether a NotPrincipal block admits ``caller``."""
    if not_principal is None:
        return True
    if not_principal == "*":
        return False
    if isinstance(not_principal, str):
        return not_principal not in _caller_identifiers(caller)
    if isinstance(not_principal, dict):
        identifiers = _caller_identifiers(caller)
        for key, entry in not_principal.items():
            kind = str(key).upper()
            if kind == "AWS" and caller.kind not in ("aws", "anonymous"):
                continue
            if kind == "SERVICE" and caller.kind != "service":
                continue
            if kind == "FEDERATED" and caller.kind != "federated":
                continue
            if caller.kind != "anonymous" and "*" in _as_tuple(entry):
                return False
            for value in _as_tuple(entry):
                if value in identifiers:
                    return False
        return True
    return True
