"""Regression tests for the restore-path incidents.

Each test pins a behaviour required by docs/slot-model.md and
docs/restore-runbook.md that previously failed in production while the
single-slot, no-meta happy path stayed green.
"""

from __future__ import annotations

import base64
import json

import pytest

from slotmantle.kms import FakeKMS
from slotmantle.restore.runner import Runner
from slotmantle.restore.unwrap import UnwrapError, unwrap_master
from slotmantle.slotfmt import manifest as M
from slotmantle.slotfmt import schema
from slotmantle.slotfmt import slots as S
from slotmantle.slotfmt.keywrap import generate_master_key
from slotmantle.slotfmt.passphrase import DEFAULT_N, PassphraseError, derive
from slotmantle.storage import FakeArchiveStore


@pytest.fixture()
def kms():
    adapter = FakeKMS()
    adapter.add_key("daily-kms")
    return adapter


@pytest.fixture()
def master_key():
    return generate_master_key()


def test_manifest_with_two_slots_and_meta_verifies_after_reload(
    kms, master_key, tmp_path
):
    manifest = schema.new_manifest(
        "arch",
        slots=[
            schema.kms_slot("daily-kms", kms, master_key),
            schema.passphrase_slot("ops-phrase", "pw", master_key),
        ],
        meta={"ops-note": "re-sealed after rotation"},
    )
    path = tmp_path / "manifest.json"
    stored = M.write(manifest, path)
    loaded = M.load(path)
    assert loaded["digest"] == stored["digest"]
    assert loaded["meta"] == {"ops-note": "re-sealed after rotation"}


def test_passphrase_only_manifest_without_meta_verifies(master_key, tmp_path):
    path = tmp_path / "manifest.json"
    M.write(
        schema.new_manifest(
            "arch", slots=[schema.passphrase_slot("ops", "pw", master_key)]
        ),
        path,
    )
    assert M.verify(M.load(path)) is True


def test_parse_slot_preserves_kdf_and_salt(master_key):
    slot = schema.passphrase_slot("ops", "pw", master_key, n=DEFAULT_N * 4)
    parsed = S.parse_slot(slot)
    assert parsed["kdf"] == slot["kdf"]
    assert parsed["salt"] == slot["salt"]
    assert parsed["ciphertext"] == slot["ciphertext"]


def test_collect_rejects_duplicate_slot_ids():
    raw = [
        {"id": "dup", "type": "kms", "ciphertext": "AA=="},
        {"id": "dup", "type": "recovery", "ciphertext": "BB=="},
    ]
    with pytest.raises(S.DuplicateSlotError):
        S.collect(raw)


def test_load_rejects_duplicate_slot_ids_even_without_digest_check(tmp_path):
    path = tmp_path / "manifest.json"
    doc = {
        "archive_id": "arch",
        "version": 1,
        "created_at": "2026-01-01T00:00:00Z",
        "slots": [
            {"id": "dup", "type": "kms", "ciphertext": "AA=="},
            {"id": "dup", "type": "recovery", "ciphertext": "BB=="},
        ],
    }
    doc["digest"] = M.compute_digest(doc)
    path.write_text(json.dumps(doc), encoding="utf-8")
    with pytest.raises(S.DuplicateSlotError):
        M.load(path, strict=False)


def test_derive_fails_on_undecodable_salt_instead_of_substituting_one():
    slot = {
        "id": "ops",
        "type": "passphrase",
        "salt": "@@@not-base64@@@",
        "kdf": {"n": 1024, "r": 8, "p": 1},
    }
    with pytest.raises(PassphraseError):
        derive("pw", slot)


def test_derive_honours_a_larger_n_from_the_manifest(master_key):
    smaller = schema.passphrase_slot("ops", "pw", master_key, n=DEFAULT_N)
    larger = schema.passphrase_slot("ops", "pw", master_key, n=DEFAULT_N * 2)
    assert derive("pw", smaller) != derive("pw", larger)


def test_wrong_passphrase_fails_and_writes_nothing(master_key, tmp_path):
    store = FakeArchiveStore()
    store.put("arch", b"secret payload", master_key)
    path = tmp_path / "manifest.json"
    M.write(
        schema.new_manifest(
            "arch", slots=[schema.passphrase_slot("ops", "right", master_key)]
        ),
        path,
    )
    destination = tmp_path / "restored.bin"
    runner = Runner(store, kms=FakeKMS())
    with pytest.raises(UnwrapError):
        runner.restore(path, destination, passphrase="wrong")
    assert not destination.exists()


def test_missing_passphrase_skips_passphrase_slots(master_key, tmp_path):
    store = FakeArchiveStore()
    store.put("arch", b"secret payload", master_key)
    path = tmp_path / "manifest.json"
    M.write(
        schema.new_manifest(
            "arch", slots=[schema.passphrase_slot("ops", "right", master_key)]
        ),
        path,
    )
    runner = Runner(store, kms=FakeKMS())
    with pytest.raises(UnwrapError):
        runner.restore(path, tmp_path / "restored.bin")


def test_explicit_empty_passphrase_is_the_only_empty_attempt(master_key, tmp_path):
    store = FakeArchiveStore()
    store.put("arch", b"empty pw payload", master_key)
    path = tmp_path / "manifest.json"
    M.write(
        schema.new_manifest(
            "arch", slots=[schema.passphrase_slot("ops", "", master_key)]
        ),
        path,
    )
    destination = tmp_path / "restored.bin"
    Runner(store, kms=FakeKMS()).restore(path, destination, passphrase="")
    assert destination.read_bytes() == b"empty pw payload"


def test_automatic_slot_is_tried_before_passphrase_even_when_listed_last(
    kms, master_key
):
    manifest = schema.new_manifest(
        "arch",
        slots=[
            schema.passphrase_slot("ops", "right", master_key),
            schema.kms_slot("daily-kms", kms, master_key),
        ],
    )
    result = unwrap_master(manifest, kms=kms, passphrase="wrong")
    assert result.slot_id == "daily-kms"
    assert result.master_key == master_key


def test_non_default_n_roundtrips_through_restore(master_key, tmp_path):
    store = FakeArchiveStore()
    store.put("arch", b"secret payload", master_key)
    path = tmp_path / "manifest.json"
    M.write(
        schema.new_manifest(
            "arch",
            slots=[
                schema.passphrase_slot(
                    "ops", "pw", master_key, n=DEFAULT_N * 4
                )
            ],
        ),
        path,
    )
    destination = tmp_path / "restored.bin"
    Runner(store, kms=FakeKMS()).restore(path, destination, passphrase="pw")
    assert destination.read_bytes() == b"secret payload"


def test_output_without_master_key_marker_is_rejected_and_not_cached(kms, master_key):
    class GarbageKMS(FakeKMS):
        def unwrap(self, key_id, ciphertext):
            return b"not a master key"

    manifest = schema.new_manifest(
        "arch", slots=[schema.kms_slot("daily-kms", kms, master_key)]
    )
    runner = Runner(FakeArchiveStore(), kms=GarbageKMS())
    with pytest.raises(UnwrapError):
        unwrap_master(
            manifest,
            kms=GarbageKMS(),
            cache=runner.cache,
            manifest_digest="sha256:deadbeef",
        )
    assert len(runner.cache) == 0


def test_new_manifest_never_resolves_to_an_old_cache_entry(tmp_path):
    store = FakeArchiveStore()
    old_key = generate_master_key()
    new_key = generate_master_key()
    store.put("arch", b"v2 payload", new_key)

    old_path = tmp_path / "v1.json"
    new_path = tmp_path / "v2.json"
    M.write(
        schema.new_manifest(
            "arch", slots=[schema.passphrase_slot("ops", "old", old_key)]
        ),
        old_path,
    )
    M.write(
        schema.new_manifest(
            "arch", slots=[schema.passphrase_slot("ops", "new", new_key)]
        ),
        new_path,
    )

    runner = Runner(store, kms=FakeKMS())
    runner.restore(old_path, tmp_path / "restored-v1.bin", passphrase="old")
    runner.restore(new_path, tmp_path / "restored-v2.bin", passphrase="new")
    assert (tmp_path / "restored-v2.bin").read_bytes() == b"v2 payload"


def test_restore_aborts_on_tampered_manifest_before_any_slot(master_key, tmp_path):
    path = tmp_path / "manifest.json"
    M.write(
        schema.new_manifest(
            "arch", slots=[schema.passphrase_slot("ops", "right", master_key)]
        ),
        path,
    )
    text = path.read_text(encoding="utf-8")
    path.write_text(text.replace("arch", "arcz"), encoding="utf-8")

    destination = tmp_path / "restored.bin"
    runner = Runner(FakeArchiveStore(), kms=FakeKMS())
    with pytest.raises(M.ManifestIntegrityError):
        runner.restore(path, destination, passphrase="right")
    assert not destination.exists()
    assert len(runner.cache) == 0


def test_bad_salt_makes_the_passphrase_slot_fail_but_other_slots_continue(
    kms, master_key
):
    good_slot = schema.kms_slot("daily-kms", kms, master_key)
    broken = {
        "id": "ops",
        "type": "passphrase",
        "salt": "@@@not-base64@@@",
        "kdf": {"n": 1024, "r": 8, "p": 1},
        "ciphertext": base64.b64encode(b"\x00" * 32).decode("ascii"),
    }
    manifest = schema.new_manifest("arch", slots=[broken, good_slot])
    result = unwrap_master(manifest, kms=kms, passphrase="pw")
    assert result.slot_id == "daily-kms"
    assert result.master_key == master_key
