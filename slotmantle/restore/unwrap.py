"""Unwrapping the archive master key from a manifest's slots."""

from __future__ import annotations

import base64
from dataclasses import dataclass
from typing import Any, Mapping

from ..slotfmt.keywrap import unwrap_key
from ..slotfmt.passphrase import derive
from ..slotfmt.slots import PASSPHRASE_TYPE, collect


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
    candidates: list[str] = []
    candidates.append("")
    if passphrase is not None:
        candidates.append(passphrase)
    last_error: Exception | None = None
    for candidate in candidates:
        try:
            return unwrap_key(derive(candidate, slot), _decode_ciphertext(slot))
        except Exception as exc:  # noqa: BLE001 - try the next candidate
            last_error = exc
    raise UnwrapError(f"passphrase slot {slot.get('id')!r} failed: {last_error}")


def unwrap_master(
    manifest: Mapping[str, Any],
    *,
    kms: Any = None,
    recovery: Any = None,
    passphrase: str | None = None,
) -> UnwrapResult:
    """Try the manifest's slots in order and return the first master key found."""
    slots = collect(manifest.get("slots", []))
    errors: list[str] = []
    for slot_id, slot in slots.items():
        slot_type = slot.get("type")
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
        return UnwrapResult(master_key=material, slot_id=slot_id)
    detail = "; ".join(errors) if errors else "manifest has no slots"
    raise UnwrapError(f"no slot produced a master key ({detail})")
