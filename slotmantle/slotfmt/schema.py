"""Convenience builders for manifests and slots.

These helpers keep the on-disk shape of manifests in one place so that
callers create slots of every kind the same way.
"""

from __future__ import annotations

import base64
import os
from datetime import datetime, timezone
from typing import Any, Iterable, Mapping, Protocol

from .keywrap import wrap_key
from .passphrase import DEFAULT_N, DEFAULT_P, DEFAULT_R, derive


def b64encode(data: bytes) -> str:
    return base64.b64encode(bytes(data)).decode("ascii")


def b64decode(text: str) -> bytes:
    return base64.b64decode(text.encode("ascii"), validate=True)


def _utc_now() -> str:
    return datetime.now(timezone.utc).replace(microsecond=0).isoformat().replace(
        "+00:00", "Z"
    )


def new_manifest(
    archive_id: str,
    *,
    slots: Iterable[Mapping[str, Any]],
    created_at: str | None = None,
    version: int = 1,
    meta: Mapping[str, Any] | None = None,
) -> dict[str, Any]:
    """Assemble a manifest document around *slots*."""
    manifest: dict[str, Any] = {
        "archive_id": archive_id,
        "created_at": created_at or _utc_now(),
        "slots": [dict(slot) for slot in slots],
        "version": version,
    }
    if meta is not None:
        manifest["meta"] = dict(meta)
    return manifest


def kms_slot(slot_id: str, kms: Any, master_key: bytes) -> dict[str, Any]:
    """Build a KMS slot; the slot id also names the KMS wrapping key."""
    wrapped = kms.wrap(slot_id, master_key)
    return {"ciphertext": b64encode(wrapped), "id": slot_id, "type": "kms"}


def recovery_slot(slot_id: str, recovery: Any, master_key: bytes) -> dict[str, Any]:
    """Build a recovery slot; the slot id also names the recovery recipient."""
    wrapped = recovery.wrap_for(slot_id, master_key)
    return {"ciphertext": b64encode(wrapped), "id": slot_id, "type": "recovery"}


def passphrase_slot(
    slot_id: str,
    passphrase: str,
    master_key: bytes,
    *,
    n: int = DEFAULT_N,
    r: int = DEFAULT_R,
    p: int = DEFAULT_P,
    salt: bytes | None = None,
) -> dict[str, Any]:
    """Build a passphrase slot wrapping *master_key* under *passphrase*."""
    salt_bytes = os.urandom(16) if salt is None else bytes(salt)
    slot: dict[str, Any] = {
        "id": slot_id,
        "type": "passphrase",
        "kdf": {"n": n, "p": p, "r": r},
        "salt": b64encode(salt_bytes),
        "ciphertext": "",
    }
    slot["ciphertext"] = b64encode(wrap_key(derive(passphrase, slot), master_key))
    return slot
