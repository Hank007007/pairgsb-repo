"""Manifest digest tests: writing, reloading and spotting tampering.

These cover the everyday path: one KMS slot, no extra sections.  The digest
stored with the manifest is what a restore checks against, so a reload must
reproduce it and any edited byte must break it.
"""

from __future__ import annotations

import json

from slotmantle.slotfmt import manifest as M


def _kms_manifest(archive_id="arch-digest"):
    return {
        "archive_id": archive_id,
        "created_at": "2026-01-02T03:04:05Z",
        "slots": [
            {"ciphertext": "QUJDRA==", "id": "daily-kms", "type": "kms"},
        ],
        "version": 1,
    }


def test_write_then_load_roundtrips_the_document(tmp_path):
    doc = _kms_manifest()
    path = tmp_path / "manifest.json"
    stored = M.write(doc, path)
    loaded = M.load(path)
    assert loaded["archive_id"] == doc["archive_id"]
    assert loaded["slots"] == doc["slots"]
    assert loaded["digest"] == stored["digest"]


def test_digest_verifies_after_reload(tmp_path):
    path = tmp_path / "manifest.json"
    M.write(_kms_manifest(), path)
    assert M.verify(M.load(path)) is True


def test_single_byte_change_fails_verification(tmp_path):
    path = tmp_path / "manifest.json"
    M.write(_kms_manifest(), path)
    text = path.read_text(encoding="utf-8")
    tampered = text.replace("arch-digest", "arch-digesu")
    assert tampered != text
    path.write_text(tampered, encoding="utf-8")
    assert M.verify(M.load(path, strict=False)) is False


def test_rewriting_a_slot_field_fails_verification(tmp_path):
    path = tmp_path / "manifest.json"
    M.write(_kms_manifest(), path)
    doc = json.loads(path.read_text(encoding="utf-8"))
    doc["slots"][0]["ciphertext"] = "WlpaWg=="
    path.write_text(
        json.dumps(doc, sort_keys=True, indent=2, ensure_ascii=False),
        encoding="utf-8",
    )
    assert M.verify(M.load(path, strict=False)) is False


def test_compute_digest_is_stable_for_the_same_document():
    doc = _kms_manifest()
    assert M.compute_digest(doc) == M.compute_digest(dict(doc))
    assert M.compute_digest(doc).startswith(M.DIGEST_PREFIX)
