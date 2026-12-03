"""Parsing and validating certificate signing requests.

The validator answers one question: may this CSR be signed, and if so what
key does the SVID carry?  Anything the CSR asks for beyond "here is my public
key" is outside the CSR's remit; see docs/svid-issuance.md §5.
"""

from __future__ import annotations

from dataclasses import dataclass

from cryptography import x509
from cryptography.exceptions import InvalidSignature, UnsupportedAlgorithm
from cryptography.hazmat.primitives.asymmetric import ec, ed25519, ed448, rsa

from .errors import CSRValidationError


@dataclass(frozen=True)
class CSRRequest:
    """The parts of a CSR the signer needs, plus what the CSR asked for."""

    csr: x509.CertificateSigningRequest
    public_key: object
    key_type: str
    requested_extensions: tuple[x509.Extension, ...]
    requested_dns_names: tuple[str, ...]


def _key_type_of(public_key: object) -> str:
    if isinstance(public_key, ec.EllipticCurvePublicKey):
        curve = public_key.curve.name
        return { "secp256r1": "ec-p256", "secp384r1": "ec-p384", "secp521r1": "ec-p521" }.get(
            curve, f"ec-{curve}"
        )
    if isinstance(public_key, rsa.RSAPublicKey):
        return f"rsa-{public_key.key_size}"
    if isinstance(public_key, (ed25519.Ed25519PublicKey, ed448.Ed448PublicKey)):
        return "ed25519" if isinstance(public_key, ed25519.Ed25519PublicKey) else "ed448"
    return type(public_key).__name__


def parse_csr(der: bytes) -> x509.CertificateSigningRequest:
    """Decode ``der`` into a CSR object.

    Raises :class:`CSRValidationError` if the bytes are not a CSR.
    """

    try:
        return x509.load_der_x509_csr(der)
    except ValueError as exc:
        raise CSRValidationError(
            f"could not parse CSR: {exc}", code="csr_malformed"
        ) from exc


def validate_csr(
    csr: x509.CertificateSigningRequest,
    *,
    allowed_key_types=None,
) -> CSRRequest:
    """Check that ``csr`` is well formed and may be signed.

    Returns a :class:`CSRRequest` describing the requested key and the
    extensions the request carries.
    """

    try:
        signature_ok = csr.is_signature_valid
    except (InvalidSignature, UnsupportedAlgorithm, ValueError) as exc:
        raise CSRValidationError(
            f"CSR signature could not be verified: {exc}", code="csr_bad_signature"
        ) from exc
    if not signature_ok:
        raise CSRValidationError(
            "CSR self-signature does not verify", code="csr_bad_signature"
        )

    public_key = csr.public_key()
    if isinstance(public_key, (ed25519.Ed25519PublicKey, ed448.Ed448PublicKey)):
        raise CSRValidationError(
            "Edwards-curve keys are not issued SVIDs", code="csr_unsupported_key"
        )
    key_type = _key_type_of(public_key)
    if allowed_key_types is not None and key_type not in allowed_key_types:
        raise CSRValidationError(
            f"key type {key_type!r} is not enabled for this signer",
            code="csr_unsupported_key",
        )

    requested_extensions = tuple(csr.extensions)
    if requested_extensions:
        oids = ", ".join(ext.oid.dotted_string for ext in requested_extensions)
        raise CSRValidationError(
            f"CSR carries {len(requested_extensions)} unauthorised extension(s): {oids}; "
            "the signer alone decides certificate contents",
            code="csr_unrequested_extension",
        )
    return CSRRequest(
        csr=csr,
        public_key=public_key,
        key_type=key_type,
        requested_extensions=requested_extensions,
        requested_dns_names=(),
    )
