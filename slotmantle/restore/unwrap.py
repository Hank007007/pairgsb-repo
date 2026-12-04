"""Unwrapping the archive master key from a manifest's slots."""

from __future__ import annotations

import base64
from dataclasses import dataclass
from typing import Any, Mapping

from ..slotfmt.keywrap import looks_like_master_key
from ..slotfmt.keywrap import unwrap_key
from ..slotfmt.passphrase import derive
from ..slotfmt.slots import PASSPHRASE_TYPE, collect, select_for_unwrap


class UnwrapError(Exception):
    """No slot in the manifest yielded a usable master key."""


@dataclass(frozen=True)
class UnwrapResult:
    """The master key obtained from a manifest, plus the slot that yielded it."""

    master_key: bytes
    slot_id: str


def _decode_ciphertext(slot: Mapping[str, Any]) -> bytes:
    text = slot.get("ciphertext")
    if not isinstance(text, str):
        raise ValueError(f"slot {slot.get('id')!r} has no ciphertext")
    return base64.b64decode(text.encode("ascii"), validate=True)


def _unwrap_with_kms(slot: Mapping[str, Any], kms: Any) -> bytes:
    return kms.unwrap(str(slot["id"]), _decode_ciphertext(slot))


def _unwrap_with_recovery(slot: Mapping[str, Any], recovery: Any) -> bytes:
    return recovery.unwrap_for(str(slot["id"]), _decode_ciphertext(slot))


def _unwrap_with_passphrase(
    slot: Mapping[str, Any], passphrase: str | None
) -> bytes:
    if passphrase is None:
        raise UnwrapError(
            f"passphrase slot {slot.get('id')!r} not attempted: no passphrase supplied"
        )
    return unwrap_key(derive(passphrase, slot), _decode_ciphertext(slot))


def unwrap_master(
    manifest: Mapping[str, Any],
    *,
    kms: Any = None,
    recovery: Any = None,
    passphrase: str | None = None,
    cache: Any = None,
    manifest_digest: str | None = None,
) -> UnwrapResult:
    """Try the manifest's slots in order and return the first master key found."""
    slots = collect(manifest.get("slots", []))
    ordered = select_for_unwrap(slots.values())
    archive_id = str(manifest.get("archive_id"))
    errors: list[str] = []
    for slot in ordered:
        slot_id = str(slot["id"])
        slot_type = slot.get("type")
        if cache is not None and manifest_digest is not None:
            cached = cache.get(archive_id, manifest_digest, slot_id)
            if cached is not None and looks_like_master_key(cached):
                return UnwrapResult(master_key=cached, slot_id=slot_id)
        try:
            if slot_type == "kms":
                material = _unwrap_with_kms(slot, kms)
            elif slot_type == "recovery":
                material = _unwrap_with_recovery(slot, recovery)
            elif slot_type == PASSPHRASE_TYPE:
                material = _unwrap_with_passphrase(slot, passphrase)
            else:
                errors.append(f"{slot_id}: unsupported slot type {slot_type!r}")
                continue
        except Exception as exc:  # noqa: BLE001 - try the next slot
            errors.append(f"{slot_id}: {exc}")
            continue
        if not looks_like_master_key(material):
            errors.append(
                f"{slot_id}: output failed the master key length/marker check"
            )
            continue
        if cache is not None and manifest_digest is not None:
            cache.put(archive_id, manifest_digest, slot_id, material)
        return UnwrapResult(master_key=material, slot_id=slot_id)
    detail = "; ".join(errors) if errors else "manifest has no slots"
    raise UnwrapError(f"no slot produced a master key ({detail})")
