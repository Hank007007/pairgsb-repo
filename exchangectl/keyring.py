"""Static key table loaded from ``keys/keys.json``."""

from __future__ import annotations

import json
from functools import lru_cache
from pathlib import Path

KEYS_PATH = Path(__file__).resolve().parent.parent / "keys" / "keys.json"


@lru_cache(maxsize=1)
def _table() -> dict:
    with KEYS_PATH.open("r", encoding="utf-8") as handle:
        return json.load(handle)


def reset_cache() -> None:
    """Drop the cached key table (used when tests supply a different key file)."""
    _table.cache_clear()


def secret_for(kid: str) -> str | None:
    entry = _table().get("issuer_keys", {}).get(kid)
    if not isinstance(entry, dict):
        return None
    secret = entry.get("secret")
    return secret if isinstance(secret, str) else None


def issuer_for(kid: str) -> str | None:
    entry = _table().get("issuer_keys", {}).get(kid)
    if not isinstance(entry, dict):
        return None
    issuer = entry.get("issuer")
    return issuer if isinstance(issuer, str) else None


def signing_key() -> tuple[str, str]:
    info = _table()["signing"]
    kid = info["kid"]
    secret = secret_for(kid)
    if secret is None:
        raise RuntimeError(f"no signing secret for kid {kid!r}")
    return kid, secret


def signing_issuer() -> str:
    return _table()["signing"]["issuer"]
