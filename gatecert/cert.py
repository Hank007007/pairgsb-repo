"""Parsing and verification of short-lived user certificates."""

from __future__ import annotations

import datetime
from dataclasses import dataclass, field
from typing import Iterable

from cryptography.exceptions import InvalidSignature
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PublicKey

from . import wire


@dataclass
class Certificate:
    """The decoded content of a user certificate."""

    key_id: str
    serial: int
    principals: list[str] = field(default_factory=list)
    valid_after: datetime.datetime = None  # type: ignore[assignment]
    valid_before: datetime.datetime = None  # type: ignore[assignment]
    critical_options: dict[str, bytes] = field(default_factory=dict)
    extensions: dict[str, bytes] = field(default_factory=dict)
    signer_key: bytes = b""
    signature: bytes = b""
    body: bytes = b""
    cert_type: int = wire.USER_CERT


def _decode_timestamp(raw: int) -> datetime.datetime:
    return datetime.datetime.fromtimestamp(raw, datetime.timezone.utc)


def parse_certificate(blob: bytes) -> Certificate:
    """Decode ``blob`` into a :class:`Certificate`.

    The certificate wire format is described in ``docs/cert-model.md``.
    Raises :class:`wire.WireError` if the blob is not a well-formed user
    certificate.
    """
    reader = wire.Reader(blob)

    key_type = reader.read_text()
    if key_type != wire.CERT_KEY_TYPE:
        raise wire.WireError(f"not a user certificate: {key_type!r}")

    reader.read_bytes()  # nonce
    reader.read_bytes()  # embedded public key
    serial = reader.read_u64()
    cert_type = reader.read_u32()
    if cert_type != wire.USER_CERT:
        raise wire.WireError(f"not a user certificate: type {cert_type}")
    key_id = reader.read_text()
    principals = reader.read_string_list()
    valid_after = _decode_timestamp(reader.read_u64())
    valid_before = _decode_timestamp(reader.read_u64())

    option_count = reader.read_u32()
    options: dict[str, bytes] = {}
    for _ in range(option_count):
        name = reader.read_text()
        value = reader.read_bytes()
        options[name] = value

    extension_count = reader.read_u32()
    extensions: dict[str, bytes] = {}
    for _ in range(extension_count):
        name = reader.read_text()
        extensions[name] = reader.read_bytes()

    reader.read_bytes()  # reserved
    reader.read_text()  # comment

    body_end = reader.position
    signer_key = reader.read_bytes()
    signature = reader.read_bytes()

    return Certificate(
        key_id=key_id,
        serial=serial,
        principals=principals,
        valid_after=valid_after,
        valid_before=valid_before,
        critical_options=options,
        extensions=extensions,
        signer_key=signer_key,
        signature=signature,
        body=blob[:body_end],
        cert_type=cert_type,
    )


def verify_ca_signature(
    certificate: Certificate, allowed_cas: Iterable[bytes]
) -> bool:
    """Check that ``certificate`` was signed by a key belonging to a CA.

    ``allowed_cas`` holds the encoded public key blobs of the CAs the host
    trusts.  Returns ``True`` when the certificate carries a valid signature.
    """
    if certificate.signer_key not in list(allowed_cas):
        return False
    try:
        key = wire.decode_ed25519_public_key(certificate.signer_key)
        key.verify(certificate.signature, certificate.body)
    except (InvalidSignature, wire.WireError, ValueError):
        return False
    return True
