"""Assembly and persistence of intake records.

The store consumes a canonical document -- a ``dict``/``list``/scalar tree
produced by :class:`jsonsieve.normalize.Normalizer`. See ``docs/store.md`` for
what the store is entitled to assume about that tree.
"""

from __future__ import annotations

import hashlib
import json
from dataclasses import dataclass
from typing import Any, Dict, List, Optional

_SEQUENCE = 0


def _next_sequence() -> int:
    global _SEQUENCE
    _SEQUENCE += 1
    return _SEQUENCE


def canonical_json(document: Any) -> str:
    """Compact, key-order-preserving serialisation of a canonical document."""

    return json.dumps(
        document,
        ensure_ascii=False,
        separators=(",", ":"),
    )


def persistence_identity(tenant: str, document: Any) -> str:
    """Stable identity of a tenant's canonical document."""

    body = canonical_json(document)
    digest = hashlib.sha256()
    digest.update(tenant.encode("utf-8"))
    digest.update(b"\x00")
    digest.update(body.encode("utf-8"))
    return digest.hexdigest()


@dataclass
class Record:
    tenant: str
    document: Any
    identity: str
    sequence: int
    serialised: str


class Store:
    """In-memory record store keyed by persistence identity."""

    def __init__(self) -> None:
        self._records: Dict[str, Record] = {}

    def put(self, tenant: str, document: Any) -> Record:
        identity = persistence_identity(tenant, document)
        existing = self._records.get(identity)
        if existing is not None:
            return existing
        serialised = canonical_json(document)
        record = Record(
            tenant=tenant,
            document=document,
            identity=identity,
            sequence=_next_sequence(),
            serialised=serialised,
        )
        self._records[identity] = record
        return record

    def get(self, identity: str) -> Optional[Record]:
        return self._records.get(identity)

    def all_records(self) -> List[Record]:
        return list(self._records.values())

    def __len__(self) -> int:
        return len(self._records)
