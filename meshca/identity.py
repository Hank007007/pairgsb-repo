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
    spiffe_id: str,
    requested_dns_names=(),
) -> ResolvedIdentity:
    """Compute the identity to issue for ``entry``.

    ``spiffe_id`` is the identifier the workload asked for.
    ``requested_dns_names`` is the list of DNS names the workload asked to
    appear in the certificate.  With neither argument the entry's own identity
    and primary DNS name are used.
    """

    identity = parse_spiffe_id(spiffe_id or entry.spiffe_id)
    names = tuple(requested_dns_names) or entry.dns_names[:1]
    return ResolvedIdentity(
        spiffe_id=str(identity),
        trust_domain=identity.trust_domain,
        dns_names=names,
        entry=entry,
    )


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
