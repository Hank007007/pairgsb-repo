"""The public entry point of the issuance service.

``MeshCA.issue`` ties the pipeline together: resolve the caller's attested
selectors to an entry, validate the CSR, decide the identity and lifetime,
and sign.  The returned object is the certificate plus the facts the service
is prepared to vouch for.
"""

from __future__ import annotations

import datetime as _dt
from dataclasses import dataclass, field

from cryptography import x509
from cryptography.hazmat.primitives.serialization import Encoding

from . import csr as csr_module
from . import identity as identity_module
from . import registry as registry_module
from .signer import Signer
from .store import Registry
from .ttl import effective_ttl


@dataclass(frozen=True)
class IssuanceRequest:
    """Everything a workload presents when asking for an SVID."""

    csr_der: bytes
    selectors: tuple[str, ...]
    spiffe_id: str | None = None
    dns_names: tuple[str, ...] = ()
    ttl_seconds: int | None = None
    metadata: dict[str, str] = field(default_factory=dict)


@dataclass(frozen=True)
class IssuedSVID:
    """The result of a successful issuance."""

    certificate: x509.Certificate
    chain: tuple[x509.Certificate, ...]
    spiffe_id: str
    dns_names: tuple[str, ...]
    ttl: _dt.timedelta
    entry_id: str

    def certificate_der(self) -> bytes:
        return self.certificate.public_bytes(Encoding.DER)

    def chain_der(self) -> tuple[bytes, ...]:
        return tuple(cert.public_bytes(Encoding.DER) for cert in self.chain)


class MeshCA:
    """Facade over the registry, identity resolver and signer."""

    def __init__(self, registry: Registry, signer: Signer, *, clock=None) -> None:
        self._registry = registry
        self._signer = signer
        self._clock = clock or (lambda: _dt.datetime.now(_dt.timezone.utc))

    @property
    def registry(self) -> Registry:
        return self._registry

    @property
    def signer(self) -> Signer:
        return self._signer

    def issue(self, request: IssuanceRequest) -> IssuedSVID:
        """Issue one SVID for ``request``."""

        match_result = registry_module.match(
            request.selectors,
            self._registry,
            trust_domain=self._signer.trust_domain,
        )
        entry = match_result.entry

        csr_request = csr_module.validate_csr(
            csr_module.parse_csr(request.csr_der),
            allowed_key_types=self._signer.allowed_key_types,
        )

        spiffe_id = request.spiffe_id or entry.spiffe_id
        dns_names = tuple(request.dns_names)

        resolved = identity_module.resolve_identity(
            entry, spiffe_id, requested_dns_names=dns_names
        )

        ttl = effective_ttl(entry.ttl_seconds, request.ttl_seconds)

        certificate = self._signer.build_certificate(
            csr_request.csr,
            spiffe_id=spiffe_id,
            dns_names=dns_names,
            ttl=ttl,
            now=self._clock(),
        )
        return IssuedSVID(
            certificate=certificate,
            chain=(self._signer.certificate,),
            spiffe_id=str(resolved.spiffe_id),
            dns_names=tuple(resolved.dns_names),
            ttl=ttl,
            entry_id=entry.entry_id,
        )
