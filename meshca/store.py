"""Registration entries and in-memory storage.

A registration entry binds a set of workload selectors to exactly one SPIFFE
ID, the DNS names that identity may present, and optional issuance overrides.
See docs/registration.md §1 and §5.
"""

from __future__ import annotations

import threading
from dataclasses import dataclass, field
from typing import Iterable

from .errors import RegistrationError
from .selectors import parse_selector
from .spiffe import parse_spiffe_id


@dataclass(frozen=True)
class RegistrationEntry:
    """One registration entry.

    Attributes mirror the registration API (docs/registration.md §1.1): the
    field names ``entry_id``, ``selectors``, ``spiffe_id``, ``dns_names``,
    ``ttl_seconds`` and ``enabled`` are part of the stored representation.
    """

    entry_id: str
    selectors: tuple[str, ...]
    spiffe_id: str
    dns_names: tuple[str, ...] = ()
    ttl_seconds: int | None = None
    enabled: bool = True
    metadata: dict[str, str] = field(default_factory=dict, compare=False)

    @classmethod
    def create(
        cls,
        entry_id: str,
        selectors: Iterable[str],
        spiffe_id: str,
        dns_names: Iterable[str] = (),
        ttl_seconds: int | None = None,
        enabled: bool = True,
        metadata: dict[str, str] | None = None,
    ) -> "RegistrationEntry":
        """Validate and normalise the fields of a new entry."""

        if not isinstance(entry_id, str) or not entry_id.strip():
            raise RegistrationError("entry_id must be a non-empty string", code="invalid_entry")
        selector_list = tuple(selectors)
        if not selector_list:
            raise RegistrationError(
                f"entry {entry_id!r} declares no selectors", code="invalid_entry"
            )
        for selector in selector_list:
            parse_selector(selector)
        if len(set(selector_list)) != len(selector_list):
            raise RegistrationError(
                f"entry {entry_id!r} repeats a selector", code="invalid_entry"
            )
        identity = parse_spiffe_id(spiffe_id, error_code="invalid_entry")
        dns_list = tuple(dns_names)
        for name in dns_list:
            if not isinstance(name, str) or not name or name != name.strip():
                raise RegistrationError(
                    f"entry {entry_id!r} has a malformed DNS name {name!r}",
                    code="invalid_entry",
                )
        if ttl_seconds is not None:
            if not isinstance(ttl_seconds, int) or isinstance(ttl_seconds, bool):
                raise RegistrationError(
                    f"entry {entry_id!r} has a non-integer ttl_seconds", code="invalid_entry"
                )
        return cls(
            entry_id=entry_id,
            selectors=selector_list,
            spiffe_id=str(identity),
            dns_names=dns_list,
            ttl_seconds=ttl_seconds,
            enabled=bool(enabled),
            metadata=dict(metadata or {}),
        )

    def selector_set(self) -> frozenset[tuple[str, str, str]]:
        """The entry's selectors, normalised for comparison."""

        return frozenset(parse_selector(selector) for selector in self.selectors)


@dataclass(frozen=True)
class TrustDomain:
    """A trust domain this instance serves."""

    name: str
    bundle_endpoint: str | None = None

    @classmethod
    def create(cls, name: str, bundle_endpoint: str | None = None) -> "TrustDomain":
        if not isinstance(name, str) or not name.strip() or "/" in name:
            raise RegistrationError(
                f"malformed trust domain name: {name!r}", code="invalid_trust_domain"
            )
        return cls(name=name.lower(), bundle_endpoint=bundle_endpoint)


class Registry:
    """In-memory store for registration entries and trust domains.

    The store is intentionally dumb: it keeps entries in insertion order and
    offers lookups by id.  Deciding which entry applies to a request is the
    job of :mod:`meshca.registry`.
    """

    def __init__(self) -> None:
        self._lock = threading.RLock()
        self._entries: dict[str, RegistrationEntry] = {}
        self._order: list[str] = []
        self._trust_domains: dict[str, TrustDomain] = {}

    # -- trust domains ---------------------------------------------------
    def add_trust_domain(self, trust_domain: TrustDomain) -> None:
        with self._lock:
            self._trust_domains[trust_domain.name] = trust_domain

    def get_trust_domain(self, name: str) -> TrustDomain | None:
        with self._lock:
            return self._trust_domains.get(name.lower())

    def trust_domains(self) -> tuple[TrustDomain, ...]:
        with self._lock:
            return tuple(self._trust_domains.values())

    # -- entries ---------------------------------------------------------
    def add_entry(self, entry: RegistrationEntry) -> RegistrationEntry:
        with self._lock:
            if entry.entry_id in self._entries:
                raise RegistrationError(
                    f"entry {entry.entry_id!r} already exists", code="duplicate_entry"
                )
            self._entries[entry.entry_id] = entry
            self._order.append(entry.entry_id)
            return entry

    def update_entry(self, entry: RegistrationEntry) -> RegistrationEntry:
        with self._lock:
            if entry.entry_id not in self._entries:
                raise RegistrationError(
                    f"entry {entry.entry_id!r} does not exist", code="unknown_entry"
                )
            self._entries[entry.entry_id] = entry
            return entry

    def get_entry(self, entry_id: str) -> RegistrationEntry | None:
        with self._lock:
            return self._entries.get(entry_id)

    def delete_entry(self, entry_id: str) -> None:
        with self._lock:
            if entry_id not in self._entries:
                raise RegistrationError(
                    f"entry {entry_id!r} does not exist", code="unknown_entry"
                )
            del self._entries[entry_id]
            self._order.remove(entry_id)

    def list_entries(self) -> tuple[RegistrationEntry, ...]:
        with self._lock:
            return tuple(self._entries[entry_id] for entry_id in self._order)

    def enabled_entries(self) -> tuple[RegistrationEntry, ...]:
        with self._lock:
            return tuple(
                self._entries[entry_id]
                for entry_id in self._order
                if self._entries[entry_id].enabled
            )
