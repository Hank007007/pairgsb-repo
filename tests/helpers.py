"""Test helpers: a throwaway CA and a CSR factory.

These are shared by the tests only; nothing in ``meshca`` imports this
module.
"""

from __future__ import annotations

import datetime as _dt

from cryptography import x509
from cryptography.hazmat.primitives import hashes, serialization
from cryptography.hazmat.primitives.asymmetric import ec, rsa
from cryptography.x509.oid import NameOID

from meshca.signer import Signer, SignerConfig


def make_ca(
    *,
    trust_domain: str = "example.org",
    key=None,
    not_before: _dt.datetime | None = None,
    not_after: _dt.datetime | None = None,
    common_name: str = "meshca test root",
):
    """Create a CA key/certificate pair suitable for a test signer."""

    key = key or ec.generate_private_key(ec.SECP384R1())
    now = _dt.datetime.now(_dt.timezone.utc)
    subject = x509.Name([x509.NameAttribute(NameOID.COMMON_NAME, common_name)])
    certificate = (
        x509.CertificateBuilder()
        .subject_name(subject)
        .issuer_name(subject)
        .public_key(key.public_key())
        .serial_number(x509.random_serial_number())
        .not_valid_before(not_before or (now - _dt.timedelta(minutes=5)))
        .not_valid_after(not_after or (now + _dt.timedelta(days=30)))
        .add_extension(x509.BasicConstraints(ca=True, path_length=None), critical=True)
        .add_extension(
            x509.KeyUsage(
                digital_signature=True,
                content_commitment=False,
                key_encipherment=False,
                data_encipherment=False,
                key_agreement=False,
                key_cert_sign=True,
                crl_sign=True,
                encipher_only=False,
                decipher_only=False,
            ),
            critical=True,
        )
        .sign(key, hashes.SHA256())
    )
    return key, certificate


def make_signer(ca_key, ca_certificate, **config_kwargs) -> Signer:
    """Wrap a CA key/certificate into a :class:`meshca.signer.Signer`."""

    config_kwargs.setdefault("trust_domain", "example.org")
    return Signer(ca_key, ca_certificate, SignerConfig(**config_kwargs))


def make_csr(
    key=None,
    *,
    extensions=(),
    subject_common_name: str | None = None,
) -> bytes:
    """Return the DER bytes of a CSR, optionally carrying extra extensions."""

    key = key or ec.generate_private_key(ec.SECP256R1())
    attributes = []
    if subject_common_name is not None:
        attributes.append(x509.NameAttribute(NameOID.COMMON_NAME, subject_common_name))
    builder = x509.CertificateSigningRequestBuilder().subject_name(x509.Name(attributes))
    for extension, critical in extensions:
        builder = builder.add_extension(extension, critical=critical)
    csr = builder.sign(key, hashes.SHA256())
    return csr.public_bytes(serialization.Encoding.DER)


def load_certificate(der: bytes) -> x509.Certificate:
    return x509.load_der_x509_certificate(der)
