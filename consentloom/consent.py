"""Consent records: deciding whether to prompt and persisting decisions.

A consent record says "this user has consented to this client for these
scopes".  Records are keyed by ``(user_id, client_id)`` and accumulate the
scopes the user has agreed to over time.
"""

from __future__ import annotations

import json
from dataclasses import dataclass
from os import PathLike
from typing import Iterable

__all__ = [
    "ConsentRecord",
    "ConsentStore",
    "ConsentRepo",
    "load_consents",
    "needs_consent",
    "record",
]


@dataclass
class ConsentRecord:
    user_id: str
    client_id: str
    scopes: set[str]


class ConsentStore:
    """In-memory consent storage.

    ``backend`` is the persistence handle the application installs at
    startup; it exposes ``load()`` returning ``{(user_id, client_id):
    scopes}`` and ``save(key, scopes)``.
    """

    def __init__(self) -> None:
        self._records: dict[tuple[str, str], set[str]] = {}

    def load(self) -> dict[tuple[str, str], set[str]]:
        return {key: set(value) for key, value in self._records.items()}

    def save(self, key: tuple[str, str], scopes: Iterable[str]) -> None:
        self._records[key] = set(scopes)


#: The persistence handle used by this module's helpers.
ConsentRepo: ConsentStore = ConsentStore()


def load_consents(path: str | PathLike[str], repo: ConsentStore) -> ConsentStore:
    """Load stored consent records from a JSON document into *repo*.

    The document is either a list of records or an object with a
    ``"consents"`` list.  Each record has ``user_id``, ``client_id`` and
    ``scopes`` keys.
    """
    with open(path, encoding="utf-8") as handle:
        payload = json.load(handle)

    entries = payload.get("consents", []) if isinstance(payload, dict) else payload
    for entry in entries:
        repo.save((entry["user_id"], entry["client_id"]), entry["scopes"])
    return repo


def _stored_scopes(repo: ConsentStore, user_id: str, client_id: str) -> set[str]:
    return repo.load().get((user_id, client_id), set())


def needs_consent(
    repo: ConsentStore,
    user_id: str,
    client_id: str,
    requested_scopes: Iterable[str],
) -> bool:
    """Return whether the consent screen must be shown for this request."""
    requested = set(requested_scopes)
    stored = _stored_scopes(repo, user_id, client_id)
    return not requested <= stored


def record(
    repo: ConsentStore,
    user_id: str,
    client_id: str,
    granted_scopes: Iterable[str],
) -> None:
    """Persist the user's consent decision for a client."""
    key = (user_id, client_id)
    merged = _stored_scopes(repo, user_id, client_id) | set(granted_scopes)
    repo.save(key, merged)
