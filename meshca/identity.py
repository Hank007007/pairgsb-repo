"""Turning a matched registration entry into the identity to issue for.

The workload's attested selectors decide *which* entry applies (see
:mod:`meshca.registry`).  Everything else about the resulting SVID — the
SPIFFE ID, the DNS names, the lifetime — is read off that entry.

See docs/registration.md §4 and §5.
"""

from __future__ import annotations

from dataclasses import dataclass

from .errors import RegistrationError
from .spiffe import parse_spiffe_id
from .store import RegistrationEntry


@dataclass(frozen=True)
class ResolvedIdentity:
    """The identity a workload is entitled to, per its registration entry."""

    spiffe_id: str
    trust_domain: str
    dns_names: tuple[str, ...]
    entry: RegistrationEntry

    @property
    def entry_id(self) -> str:
        return self.entry.entry_id


def resolve_identity(
    entry: RegistrationEntry,
    spiffe_id: str | None,
    requested_dns_names=None,
) -> ResolvedIdentity:
    """Compute the identity to issue for ``entry``.

    The workload never chooses its own identity (docs/registration.md 4):
    the signed SPIFFE ID is always the entry's.  A requested ``spiffe_id``
    is only accepted when its trust domain and exact path match the entry;
    partial, sibling, deeper or percent-encoded variants are rejected.

    DNS names are a closed allow-list (docs/registration.md 5).  Every
    requested name must be on the entry's list (exact, case-insensitive
    ASCII match); the certificate still carries the full deduplicated
    allow-list, never the raw request.
    """

    identity = parse_spiffe_id(entry.spiffe_id, error_code="invalid_entry")
    if spiffe_id is not None:
        requested = parse_spiffe_id(spiffe_id)
        if requested.trust_domain != identity.trust_domain or requested.path != identity.path:
            raise RegistrationError(
                f"requested SPIFFE ID {spiffe_id!r} is not authorised by entry "
                f"{entry.entry_id!r} ({entry.spiffe_id!r})",
                code="untrusted_identity",
            )

    allow_list = _deduplicate_dns(entry.dns_names)
    if requested_dns_names:
        allowed = {name.lower() for name in allow_list}
        for name in requested_dns_names:
            if not isinstance(name, str) or not name or name != name.strip():
                raise RegistrationError(
                    f"malformed requested DNS name: {name!r}",
                    code="dns_name_not_allowed",
                )
            if name.lower() not in allowed:
                raise RegistrationError(
                    f"DNS name {name!r} is not authorised by entry {entry.entry_id!r}",
                    code="dns_name_not_allowed",
                )

    return ResolvedIdentity(
        spiffe_id=str(identity),
        trust_domain=identity.trust_domain,
        dns_names=allow_list,
        entry=entry,
    )


def _deduplicate_dns(names) -> tuple[str, ...]:
    """Return ``names`` with case-insensitive duplicates removed, order kept."""

    seen: set[str] = set()
    unique: list[str] = []
    for name in names:
        key = name.lower()
        if key not in seen:
            seen.add(key)
            unique.append(name)
    return tuple(unique)


def entry_trust_domain(entry: RegistrationEntry) -> str:
    """The trust domain an entry's SPIFFE ID belongs to."""

    return parse_spiffe_id(entry.spiffe_id, error_code="invalid_entry").trust_domain


def entry_workload_path(entry: RegistrationEntry) -> str:
    """The workload path an entry's SPIFFE ID lives under."""

    return parse_spiffe_id(entry.spiffe_id, error_code="invalid_entry").path


def assert_same_trust_domain(entry: RegistrationEntry, trust_domain: str) -> None:
    """Raise unless ``entry`` belongs to ``trust_domain``."""

    if entry_trust_domain(entry) != trust_domain.lower():
        raise RegistrationError(
            f"entry {entry.entry_id!r} belongs to a different trust domain",
            code="trust_domain_mismatch",
        )
