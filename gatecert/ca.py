"""Certificate authority support: key material and short-lived user certs."""

from __future__ import annotations

import base64
import hashlib
import secrets
from dataclasses import dataclass
from typing import Iterable, Mapping, Optional

from cryptography.hazmat.primitives import serialization
from cryptography.hazmat.primitives.asymmetric.ed25519 import Ed25519PrivateKey

from . import wire

SUPPORTED_CRITICAL_OPTIONS = frozenset(
    {
        "force-command",
        "source-address",
        "verify-required",
    }
)

SUPPORTED_EXTENSIONS = frozenset(
    {
        "permit-pty",
        "permit-agent-forwarding",
        "permit-port-forwarding",
        "permit-X11-forwarding",
        "permit-user-rc",
    }
)


@dataclass(frozen=True)
class CA:
    """A certificate authority as loaded by the signing service."""

    name: str
    private_key: Ed25519PrivateKey
    public_key_blob: bytes

    @classmethod
    def from_private_bytes(cls, name: str, raw: bytes) -> "CA":
        key = Ed25519PrivateKey.from_private_bytes(raw)
        blob = wire.encode_ed25519_public_key(key.public_key())
        return cls(name=name, private_key=key, public_key_blob=blob)

    @classmethod
    def from_pem(cls, name: str, pem: bytes) -> "CA":
        key = serialization.load_pem_private_key(pem, password=None)
        if not isinstance(key, Ed25519PrivateKey):
            raise ValueError("gatecert CAs must use ed25519 keys")
        blob = wire.encode_ed25519_public_key(key.public_key())
        return cls(name=name, private_key=key, public_key_blob=blob)

    def private_bytes(self) -> bytes:
        return self.private_key.private_bytes(
            serialization.Encoding.Raw,
            serialization.PrivateFormat.Raw,
            serialization.NoEncryption(),
        )

    def public_bytes(self) -> bytes:
        return self.public_key_blob


def ca_key_id(public_key_blob: bytes) -> str:
    """Return the stable identifier used to key revocations for a CA key.

    ``public_key_blob`` is the encoded public key of the CA (the same bytes
    that appear on the wire).
    """
    digest = hashlib.sha256(public_key_blob).digest()
    return "SHA256:" + base64.b64encode(digest).decode("ascii").rstrip("=")


def _option_pairs(
    options: Optional[Mapping[str, object]],
) -> list[tuple[str, bytes]]:
    pairs: list[tuple[str, bytes]] = []
    if not options:
        return pairs
    for name, value in options.items():
        if isinstance(value, (bytes, bytearray)):
            encoded = bytes(value)
        elif value is None:
            encoded = b""
        else:
            encoded = str(value).encode("utf-8")
        pairs.append((str(name), encoded))
    return pairs


def _extension_pairs(
    extensions: Optional[Iterable[object]],
) -> list[tuple[str, bytes]]:
    pairs: list[tuple[str, bytes]] = []
    if not extensions:
        return pairs
    for item in extensions:
        if isinstance(item, str):
            name, sep, value = item.partition("=")
            pairs.append((name, value.encode("utf-8") if sep else b""))
        else:
            name, value = item  # type: ignore[misc]
            pairs.append((str(name), bytes(value)))
    return pairs


def _encode_option_section(pairs: list[tuple[str, bytes]]) -> bytes:
    out = [wire.u32(len(pairs))]
    for name, value in pairs:
        out.append(wire.text(name))
        out.append(wire.string(value))
    return b"".join(out)


def issue_certificate(
    ca: CA,
    key_id: str,
    principals: Iterable[str],
    valid_after: int,
    valid_before: int,
    *,
    serial: Optional[int] = None,
    critical_options: Optional[Mapping[str, object]] = None,
    extensions: Optional[Iterable[object]] = None,
    comment: str = "",
) -> bytes:
    """Issue a short-lived OpenSSH-style user certificate.

    ``valid_after`` and ``valid_before`` are UTC seconds since the epoch.
    The returned value is the complete certificate blob (body plus
    signature), suitable for handing to a bastion host.
    """
    principal_list = [str(p) for p in principals]
    if not principal_list:
        raise ValueError("a certificate needs at least one principal")

    if serial is None:
        serial = secrets.randbelow((1 << 64) - 1) + 1
    elif not 1 <= int(serial) < 1 << 64:
        raise ValueError("serial must be an integer in [1, 2**64)")

    option_pairs = _option_pairs(critical_options)
    for name, value in option_pairs:
        if name not in SUPPORTED_CRITICAL_OPTIONS:
            raise ValueError(f"unsupported critical option: {name!r}")
        if name == "verify-required" and value:
            raise ValueError("verify-required takes an empty value")

    nonce = secrets.token_bytes(8)

    body = b"".join(
        [
            wire.text(wire.CERT_KEY_TYPE),
            wire.string(nonce),
            wire.string(ca.public_key_blob),
            wire.u64(serial),
            wire.u32(wire.USER_CERT),
            wire.text(key_id),
            wire.u32(len(principal_list)),
            *[wire.text(p) for p in principal_list],
            wire.u64(int(valid_after)),
            wire.u64(int(valid_before)),
            _encode_option_section(option_pairs),
            _encode_option_section(_extension_pairs(extensions)),
            wire.string(b""),
            wire.text(comment),
        ]
    )

    signature = ca.private_key.sign(body)
    return body + wire.string(ca.public_key_blob) + wire.string(signature)


def load_ca_private_key(path: str, name: str) -> CA:
    with open(path, "rb") as handle:
        raw = handle.read()
    if raw.lstrip().startswith(b"-----BEGIN"):
        return CA.from_pem(name, raw)
    return CA.from_private_bytes(name, base64.b64decode(raw.strip()))


def encode_ca_private_key(ca: CA) -> bytes:
    return base64.b64encode(ca.private_bytes()) + b"\n"
