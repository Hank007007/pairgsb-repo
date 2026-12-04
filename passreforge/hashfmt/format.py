"""Stored password-hash parsing, serialization and key derivation."""

from __future__ import annotations

import base64
import hashlib
import hmac
import secrets
from dataclasses import dataclass

CURRENT_ALGO = "scrypt"
LEGACY_ALGO = "pbkdf2_sha256"

DEFAULT_DKLEN = 32
DEFAULT_SALT_BYTES = 16


@dataclass(frozen=True)
class Parsed:
    """A stored password hash decomposed into its parts."""

    algo: str
    params: dict[str, int]
    salt: bytes
    digest: bytes
    key_id: str = ""


def _b64encode(raw: bytes) -> str:
    return base64.b64encode(raw).decode("ascii")


def _b64decode(text: str) -> bytes:
    try:
        return base64.b64decode(text.encode("ascii"), validate=True)
    except Exception as exc:  # noqa: BLE001 - normalized to the format contract
        raise ValueError("invalid base64 field") from exc


def _parse_decimal(field: str, *, label: str) -> int:
    """Parse a strict non-negative decimal integer field."""
    if not field or any(char < "0" or char > "9" for char in field):
        raise ValueError(f"{label} must be a decimal integer")
    return int(field)


def _parse_scrypt_params(field: str) -> dict[str, int]:
    parts = field.split(":")
    if len(parts) != 3:
        raise ValueError("scrypt parameters must be ln:r:p")
    ln = _parse_decimal(parts[0], label="ln")
    r = _parse_decimal(parts[1], label="r")
    p = _parse_decimal(parts[2], label="p")
    if ln < 0 or r < 1 or p < 1:
        raise ValueError("scrypt parameters out of range")
    return {"ln": ln, "r": r, "p": p}


def _parse_scrypt(fields: list[str]) -> Parsed:
    if len(fields) != 5:
        raise ValueError("unsupported stored hash layout")
    params = _parse_scrypt_params(fields[1])
    salt = _b64decode(fields[2])
    digest = _b64decode(fields[3])
    key_id = fields[4]
    if not key_id:
        raise ValueError("stored hash key id is missing")
    return Parsed(
        algo=CURRENT_ALGO, params=params, salt=salt, digest=digest, key_id=key_id
    )


def _parse_legacy(fields: list[str]) -> Parsed:
    if len(fields) != 4:
        raise ValueError("unsupported stored hash layout")
    iterations = _parse_decimal(fields[1], label="iterations")
    salt = _b64decode(fields[2])
    digest_field = fields[3]
    if digest_field.count(":") != 1:
        raise ValueError("legacy digest field must be <key_id>:<digest>")
    key_id, digest_text = digest_field.split(":")
    if not key_id or not digest_text:
        raise ValueError("legacy key id and digest must be non-empty")
    digest = _b64decode(digest_text)
    return Parsed(
        algo=LEGACY_ALGO,
        params={"iterations": iterations},
        salt=salt,
        digest=digest,
        key_id=key_id,
    )


def parse_hash(value: str) -> Parsed:
    """Parse a stored hash value into a :class:`Parsed`.

    Both the current ``scrypt`` layout (five ``$``-separated fields) and the
    historical ``pbkdf2_sha256`` layout (four fields, with the key id embedded
    in the final ``<key_id>:<digest>`` field) are accepted. Any value that does
    not conform to ``docs/hash-format.md`` raises :class:`ValueError`.
    """
    if not isinstance(value, str):
        raise ValueError("stored hash must be a string")
    fields = value.split("$")
    algo = fields[0]
    if algo == CURRENT_ALGO:
        return _parse_scrypt(fields)
    if algo == LEGACY_ALGO:
        return _parse_legacy(fields)
    raise ValueError(f"unsupported algorithm {algo!r}")


def serialize(parsed: Parsed, key_id: str | None = None) -> str:
    """Render ``parsed`` as a current-layout stored value."""
    from passreforge.login import policy as policy_mod

    if key_id is None:
        key_id = parsed.key_id
    if not policy_mod.DEFAULT_POLICY.minimum_ok(parsed.params):
        raise ValueError("parameters are below the policy floor")
    if not key_id:
        raise ValueError("a key id is required")
    if parsed.algo == CURRENT_ALGO:
        ln = parsed.params["ln"]
        r = parsed.params["r"]
        p = parsed.params["p"]
        params_field = f"{ln}:{r}:{p}"
    else:
        raise ValueError(f"cannot serialize algorithm {parsed.algo!r}")
    return "$".join(
        (
            CURRENT_ALGO,
            params_field,
            _b64encode(parsed.salt),
            _b64encode(parsed.digest),
            key_id,
        )
    )


def derive(
    algo: str,
    params: dict[str, int],
    salt: bytes,
    password: str | bytes,
    pepper: bytes,
    *,
    dklen: int = DEFAULT_DKLEN,
) -> bytes:
    """Derive a key for ``password`` with the given pepper."""
    if isinstance(password, str):
        password_bytes = password.encode("utf-8")
    else:
        password_bytes = password
    material = password_bytes + pepper
    if algo == CURRENT_ALGO:
        n = 2 ** int(params["ln"])
        r = int(params["r"])
        # scrypt needs roughly 128 * n * r bytes of working memory; leave headroom
        # so the platform default limit does not reject the configured parameters.
        maxmem = 128 * n * r * 2 + 1024 * 1024
        return hashlib.scrypt(
            material,
            salt=salt,
            n=n,
            r=r,
            p=int(params["p"]),
            dklen=dklen,
            maxmem=maxmem,
        )
    if algo == LEGACY_ALGO:
        return hashlib.pbkdf2_hmac(
            "sha256", material, salt, int(params["iterations"]), dklen=dklen
        )
    raise ValueError(f"unsupported algorithm {algo!r}")


def matches(expected: bytes, actual: bytes) -> bool:
    """Constant-time digest comparison."""
    return hmac.compare_digest(expected, actual)


def new_salt(nbytes: int = DEFAULT_SALT_BYTES) -> bytes:
    return secrets.token_bytes(nbytes)


def make_hash(
    password: str,
    params: dict[str, int],
    salt: bytes,
    key_id: str,
    pepper: bytes,
    *,
    algo: str = CURRENT_ALGO,
) -> str:
    """Build a stored value for ``password``."""
    digest = derive(algo, params, salt, password, pepper)
    if algo != CURRENT_ALGO:
        raise ValueError(f"cannot serialize algorithm {algo!r}")
    parsed = Parsed(
        algo=algo,
        params=dict(params),
        salt=salt,
        digest=digest,
        key_id=key_id,
    )
    return serialize(parsed)
