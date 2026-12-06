"""Manifest reading, writing and digest handling.

A manifest is a JSON document describing one archive version: which archive it
belongs to, when it was produced, and the key slots that wrap the archive's
master key.  The document carries a digest over its own contents so that a
restore can tell a well-formed manifest from one that has been altered.
"""

from __future__ import annotations

import hashlib
import hmac
import json
import os
from typing import Any, Mapping

DIGEST_FIELD = "digest"
DIGEST_PREFIX = "sha256:"


class ManifestError(Exception):
    """Base class for manifest problems."""


class ManifestFormatError(ManifestError):
    """The manifest is not valid JSON or is missing required structure."""


class ManifestIntegrityError(ManifestError):
    """The manifest digest does not match its contents."""


def digest_payload(manifest: Mapping[str, Any]) -> dict[str, Any]:
    """Return the portion of *manifest* covered by the digest."""
    return {key: value for key, value in manifest.items() if key != DIGEST_FIELD}


def compute_digest(manifest: Mapping[str, Any]) -> str:
    """Compute the ``sha256:`` digest for *manifest*."""
    payload = digest_payload(manifest)
    encoded = json.dumps(
        payload, sort_keys=True, separators=(",", ":"), ensure_ascii=False
    )
    return DIGEST_PREFIX + hashlib.sha256(encoded.encode("utf-8")).hexdigest()


def verify(manifest: Mapping[str, Any]) -> bool:
    """True when *manifest* carries a digest matching its contents."""
    provided = manifest.get(DIGEST_FIELD)
    if not isinstance(provided, str):
        return False
    expected = compute_digest(digest_payload(manifest))
    return hmac.compare_digest(provided, expected)


def write(manifest: Mapping[str, Any], path: str | os.PathLike[str]) -> dict[str, Any]:
    """Write *manifest* to *path* and return the document that was stored."""
    document = digest_payload(manifest)
    document[DIGEST_FIELD] = compute_digest(document)
    text = json.dumps(document, sort_keys=True, indent=2, ensure_ascii=False)
    with open(path, "w", encoding="utf-8") as handle:
        handle.write(text)
        handle.write("\n")
    return document


def load(
    path: str | os.PathLike[str], *, strict: bool = True
) -> dict[str, Any]:
    """Read a manifest from *path*.

    With ``strict`` enabled the digest is checked and a mismatch raises
    :class:`ManifestIntegrityError`; with it disabled the document is returned
    as parsed.
    """
    with open(path, "r", encoding="utf-8") as handle:
        try:
            manifest = json.load(handle)
        except json.JSONDecodeError as exc:
            raise ManifestFormatError(f"manifest is not valid JSON: {exc}") from exc
    if not isinstance(manifest, dict):
        raise ManifestFormatError("manifest must be a JSON object")
    if strict:
        if not verify(manifest):
            raise ManifestIntegrityError(f"manifest digest mismatch: {path}")
        _validate_slots(manifest)
    return manifest


def _validate_slots(manifest: Mapping[str, Any]) -> None:
    """Check the slot section of *manifest*, raising on malformed entries."""
    from .slots import SlotFormatError, collect

    raw_slots = manifest.get("slots", [])
    if not isinstance(raw_slots, list):
        raise ManifestFormatError("manifest slots must be an array")
    try:
        collect(raw_slots)
    except SlotFormatError as exc:
        raise ManifestFormatError(str(exc)) from exc
