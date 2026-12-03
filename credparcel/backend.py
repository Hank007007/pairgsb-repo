"""Stand-in for the upstream credential service.

The backend is the only place credentials are actually minted. Every mint
produces a new credential version, so a lease's ``credential_version`` is the
identity of the credential currently attached to it.
"""

from __future__ import annotations

from dataclasses import dataclass
from typing import Dict, FrozenSet, Tuple

from .errors import LeaseError


@dataclass(frozen=True)
class Credential:
    """A concrete credential handed back to callers."""

    secret: str
    version: str
    scopes: FrozenSet[str]


class Backend:
    """Mints and stores credentials for the lifetime of the process."""

    def __init__(self) -> None:
        self._sequence = 0
        self._credentials: Dict[Tuple[str, str], Credential] = {}

    def mint(self, lease_id: str, scopes: FrozenSet[str]) -> str:
        """Mint a fresh credential and return its version."""

        self._sequence += 1
        version = f"v{self._sequence:04d}"
        self._credentials[(lease_id, version)] = Credential(
            secret=f"cred-{lease_id}-{version}",
            version=version,
            scopes=frozenset(scopes),
        )
        return version

    def fetch(self, lease_id: str, version: str) -> Credential:
        """Return the credential minted for ``lease_id`` at ``version``."""

        try:
            return self._credentials[(lease_id, version)]
        except KeyError:
            raise LeaseError(
                "unknown_credential",
                f"no credential {version!r} for lease {lease_id!r}",
            ) from None
