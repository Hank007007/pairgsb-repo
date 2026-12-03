"""Certificate construction.

The signer owns everything that ends up in the certificate: key usage,
extended key usage, subject alternative names and lifetime.  See
docs/svid-issuance.md §2, §3.4 and §4.1.
"""

from __future__ import annotations

import datetime as _dt
from dataclasses import dataclass, field

from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec, ed25519, padding, rsa
from cryptography.x509.oid import ExtendedKeyUsageOID, NameOID

from .errors import IssuanceError
from .policy import DEFAULT_SVID_TTL, MAX_SVID_TTL


@dataclass(frozen=True)
class SignerConfig:
    """Static configuration of the signing service."""

    trust_domain: str
    common_name: str = "meshca workload signer"
    default_ttl: _dt.timedelta = DEFAULT_SVID_TTL
    max_ttl: _dt.timedelta = MAX_SVID_TTL
    allowed_key_types: tuple[str, ...] = ("ec-p256", "ec-p384", "ec-p521", "rsa-2048", "rsa-3072")
    extra_metadata: dict[str, str] = field(default_factory=dict)


class Signer:
    """Signs SVIDs with a single issuing key."""

    def __init__(
        self,
        private_key,
        certificate: x509.Certificate,
        config: SignerConfig,
    ) -> None:
        self._private_key = private_key
        self._certificate = certificate
        self._config = config
        if config.max_ttl > MAX_SVID_TTL:
            raise IssuanceError(
                f"configured max TTL {config.max_ttl} exceeds the ceiling {MAX_SVID_TTL}",
                code="ttl_out_of_range",
            )

    # -- properties ------------------------------------------------------
    @property
    def config(self) -> SignerConfig:
        return self._config

    @property
    def certificate(self) -> x509.Certificate:
        return self._certificate

    @property
    def trust_domain(self) -> str:
        return self._config.trust_domain

    @property
    def allowed_key_types(self) -> tuple[str, ...]:
        return self._config.allowed_key_types

    def certificate_pem(self) -> bytes:
        return self._certificate.public_bytes(serialization.Encoding.PEM)

    # -- signing ---------------------------------------------------------
    def _sign_algorithm(self, public_key) -> tuple[hashes.HashAlgorithm, object | None]:
        if isinstance(self._private_key, ec.EllipticCurvePrivateKey):
            if self._private_key.curve.key_size >= 384:
                return hashes.SHA384(), None
            return hashes.SHA256(), None
        if isinstance(self._private_key, rsa.RSAPrivateKey):
            return hashes.SHA256(), padding.PKCS1v15()
        if isinstance(self._private_key, ed25519.Ed25519PrivateKey):
            return None, None
        raise IssuanceError(
            f"unsupported signer key type {type(self._private_key).__name__}",
            code="unsupported_signer_key",
        )

    def build_certificate(
        self,
        csr,
        *,
        spiffe_id: str,
        dns_names=(),
        ttl: _dt.timedelta,
        now: _dt.datetime | None = None,
    ) -> x509.Certificate:
        """Build and sign one SVID.

        ``csr`` supplies the subject public key.  ``spiffe_id`` and
        ``dns_names`` are the identity the certificate asserts; ``ttl`` is the
        lifetime the caller has settled on.
        """

        issued_at = now or _dt.datetime.now(_dt.timezone.utc)
        if ttl > self._config.max_ttl:
            raise IssuanceError(
                f"TTL {ttl} exceeds the ceiling {self._config.max_ttl}",
                code="ttl_out_of_range",
            )

        subject = x509.Name(
            [x509.NameAttribute(NameOID.COMMON_NAME, str(spiffe_id))]
        )

        san_entries = [x509.UniformResourceIdentifier(str(spiffe_id))]
        for name in dns_names:
            san_entries.append(x509.DNSName(name))

        builder = (
            x509.CertificateBuilder()
            .subject_name(subject)
            .issuer_name(self._certificate.subject)
            .public_key(csr.public_key())
            .serial_number(x509.random_serial_number())
            .not_valid_before(issued_at - _dt.timedelta(minutes=1))
            .not_valid_after(issued_at + ttl)
            .add_extension(
                x509.KeyUsage(
                    digital_signature=True,
                    content_commitment=False,
                    key_encipherment=False,
                    data_encipherment=False,
                    key_agreement=False,
                    key_cert_sign=False,
                    crl_sign=False,
                    encipher_only=False,
                    decipher_only=False,
                ),
                critical=True,
            )
            .add_extension(
                x509.ExtendedKeyUsage(
                    [ExtendedKeyUsageOID.SERVER_AUTH, ExtendedKeyUsageOID.CLIENT_AUTH]
                ),
                critical=False,
            )
            .add_extension(
                x509.BasicConstraints(ca=False, path_length=None),
                critical=True,
            )
            .add_extension(
                x509.SubjectAlternativeName(san_entries),
                critical=False,
            )
            .add_extension(
                x509.AuthorityKeyIdentifier.from_issuer_public_key(
                    self._certificate.public_key()
                ),
                critical=False,
            )
        )

        algorithm, rsa_padding = self._sign_algorithm(csr.public_key())
        if rsa_padding is None and algorithm is None:
            return builder.sign(self._private_key, None)
        if rsa_padding is None:
            return builder.sign(self._private_key, algorithm)
        return builder.sign(self._private_key, algorithm, rsa_padding)
