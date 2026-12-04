"""Slot parsing, de-duplication and unwrap ordering."""

from __future__ import annotations

from typing import Any, Iterable, Mapping

PASSPHRASE_TYPE = "passphrase"
AUTOMATIC_TYPES = ("kms", "recovery")


class SlotFormatError(Exception):
    """A slot entry is malformed."""


class DuplicateSlotError(SlotFormatError):
    """Two slots in the same manifest declare the same id."""


def parse_slot(raw: Mapping[str, Any]) -> dict[str, Any]:
    """Turn one raw manifest slot entry into a normalised slot record.

    Every member the slot declares is preserved so that fields which affect
    unwrapping (``id``, ``type``, ``salt``, ``kdf``, ``ciphertext`` and any
    future members) survive a manifest load unchanged.
    """
    if not isinstance(raw, Mapping):
        raise SlotFormatError("slot must be a JSON object")
    slot_id = raw.get("id")
    slot_type = raw.get("type")
    if not isinstance(slot_id, str) or not slot_id:
        raise SlotFormatError("slot is missing a non-empty id")
    if not isinstance(slot_type, str) or not slot_type:
        raise SlotFormatError(f"slot {slot_id!r} is missing a type")
    return dict(raw)


def collect(raw_slots: Iterable[Mapping[str, Any]]) -> dict[str, dict[str, Any]]:
    """Parse *raw_slots* and index them by slot id, keeping manifest order."""
    slots: dict[str, dict[str, Any]] = {}
    for raw in raw_slots:
        slot = parse_slot(raw)
        if slot["id"] in slots:
            raise DuplicateSlotError(
                f"duplicate slot id {slot['id']!r} in manifest"
            )
        slots[slot["id"]] = slot
    return slots


def select_for_unwrap(slots: Iterable[Mapping[str, Any]]) -> list[Mapping[str, Any]]:
    """Order slots for unwrapping: automatic slots first, passphrase slots last."""
    ordered = list(slots)
    automatic = [slot for slot in ordered if slot.get("type") != PASSPHRASE_TYPE]
    passphrase = [slot for slot in ordered if slot.get("type") == PASSPHRASE_TYPE]
    return automatic + passphrase
