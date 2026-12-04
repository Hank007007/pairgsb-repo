"""Per-client delegation policies.

Each client that may exchange tokens has one policy entry.  Policies are
loaded from ``policies/policies.json`` by default and can be replaced at
runtime; every successful load increments a monotonically increasing version.
"""

from __future__ import annotations

import json
import threading
from dataclasses import dataclass
from pathlib import Path
from typing import Any, Mapping

from .errors import PolicyError, UnknownClient

DEFAULT_POLICIES_PATH = Path(__file__).resolve().parent.parent / "policies" / "policies.json"


@dataclass(frozen=True)
class DelegationPolicy:
    client_id: str
    allowed_subject_issuers: tuple[str, ...]
    allowed_audiences: tuple[str, ...]
    allowed_scopes: tuple[str, ...]
    max_ttl: int
    require_actor: bool


def _string_tuple(raw: Mapping[str, Any], key: str) -> tuple[str, ...]:
    value = raw.get(key, ())
    if value is None:
        return ()
    if isinstance(value, str):
        value = [value]
    if not isinstance(value, (list, tuple)):
        raise PolicyError(f"{key} must be an array of strings")
    return tuple(str(item) for item in value)


def load_policy(client_id: str, raw: Mapping[str, Any]) -> DelegationPolicy:
    """Compile one policy entry."""
    if not isinstance(raw, Mapping):
        raise PolicyError(f"policy for {client_id!r} must be an object")
    try:
        max_ttl = int(raw.get("max_ttl", 300))
    except (TypeError, ValueError) as exc:
        raise PolicyError(f"max_ttl for {client_id!r} must be an integer") from exc
    if max_ttl <= 0:
        raise PolicyError(f"max_ttl for {client_id!r} must be positive")
    return DelegationPolicy(
        client_id=client_id,
        allowed_subject_issuers=_string_tuple(raw, "allowed_subject_issuers"),
        allowed_audiences=_string_tuple(raw, "allowed_audiences"),
        allowed_scopes=_string_tuple(raw, "allowed_scopes"),
        max_ttl=max_ttl,
        require_actor=bool(raw.get("require_actor", False)),
    )


class PolicyStore:
    """Holds the current policy table and its version."""

    def __init__(
        self,
        policies: Mapping[str, Mapping[str, Any]] | None = None,
        path: str | Path | None = None,
    ) -> None:
        self._lock = threading.Lock()
        self._path = Path(path) if path is not None else DEFAULT_POLICIES_PATH
        if policies is None:
            policies = self._read_file(self._path)
        self._policies = self._compile(policies)
        self._version = 1

    @staticmethod
    def _read_file(path: Path) -> Mapping[str, Mapping[str, Any]]:
        try:
            with path.open("r", encoding="utf-8") as handle:
                data = json.load(handle)
        except (OSError, ValueError) as exc:
            raise PolicyError(f"cannot read policy file {path}") from exc
        if not isinstance(data, Mapping):
            raise PolicyError("policy file must contain an object")
        return data

    @staticmethod
    def _compile(
        policies: Mapping[str, Mapping[str, Any]]
    ) -> dict[str, DelegationPolicy]:
        return {client_id: load_policy(client_id, raw) for client_id, raw in policies.items()}

    @property
    def version(self) -> int:
        with self._lock:
            return self._version

    def get(self, client_id: str) -> DelegationPolicy:
        with self._lock:
            policy = self._policies.get(client_id)
        if policy is None:
            raise UnknownClient(client_id)
        return policy

    def reload(
        self, policies: Mapping[str, Mapping[str, Any]] | None = None
    ) -> int:
        """Replace the policy table and return the new version."""
        if policies is None:
            policies = self._read_file(self._path)
        compiled = self._compile(policies)
        with self._lock:
            self._policies = compiled
            self._version += 1
            return self._version
