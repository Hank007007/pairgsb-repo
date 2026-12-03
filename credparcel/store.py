"""In-memory lease storage."""

from __future__ import annotations

from typing import Dict, Iterable, List, Optional

from .errors import LeaseError
from .leases import Lease


class LeaseStore:
    """Holds every lease the process knows about, keyed by lease id."""

    def __init__(self) -> None:
        self._leases: Dict[str, Lease] = {}
        self._counter = 0

    def next_id(self) -> str:
        self._counter += 1
        return f"L-{self._counter:04d}"

    def put(self, lease: Lease) -> None:
        self._leases[lease.lease_id] = lease

    def find(self, lease_id: str) -> Optional[Lease]:
        return self._leases.get(lease_id)

    def require(self, lease_id: str) -> Lease:
        lease = self._leases.get(lease_id)
        if lease is None:
            raise LeaseError("unknown_lease", f"no such lease: {lease_id!r}")
        return lease

    def all_leases(self) -> List[Lease]:
        return list(self._leases.values())

    def leases_for_subject(self, subject: str) -> Iterable[Lease]:
        return [lease for lease in self._leases.values() if lease.subject == subject]
