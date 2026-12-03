"""Restore-path tests: unwrapping, running a restore, caching."""

from __future__ import annotations

import base64

import pytest

from slotmantle.kms import FakeKMS
from slotmantle.restore.cache import MasterKeyCache
from slotmantle.restore.runner import Runner
from slotmantle.restore.unwrap import UnwrapError, unwrap_master
from slotmantle.slotfmt import manifest as M
from slotmantle.slotfmt import schema
from slotmantle.slotfmt.keywrap import generate_master_key
from slotmantle.storage import FakeArchiveStore


@pytest.fixture()
def kms():
    return _kms_with_key("daily-kms")


def _kms_with_key(key_id: str) -> FakeKMS:
    adapter = FakeKMS()
    adapter.add_key(key_id)
    return adapter


@pytest.fixture()
def master_key():
    return generate_master_key()


def test_unwrap_through_a_kms_slot(kms, master_key):
    manifest = schema.new_manifest(
        "arch-1",
        slots=[schema.kms_slot("daily-kms", kms, master_key)],
    )
    result = unwrap_master(manifest, kms=kms)
    assert result.master_key == master_key
    assert result.slot_id == "daily-kms"


def test_passphrase_slot_roundtrips_at_the_slot_layer(master_key):
    slot = schema.passphrase_slot("ops-phrase", "correct horse", master_key)
    ciphertext = base64.b64decode(slot["ciphertext"])
    from slotmantle.slotfmt.keywrap import unwrap_key
    from slotmantle.slotfmt.passphrase import derive

    assert unwrap_key(derive("correct horse", slot), ciphertext) == master_key


def test_kms_slot_wins_when_it_comes_first(kms, master_key):
    passphrase = schema.passphrase_slot("ops-phrase", "correct horse", master_key)
    manifest = schema.new_manifest(
        "arch-3",
        slots=[schema.kms_slot("daily-kms", kms, master_key), passphrase],
    )
    result = unwrap_master(manifest, kms=kms, passphrase="correct horse")
    assert result.slot_id == "daily-kms"


def test_unwrap_without_any_usable_slot_raises(kms, master_key):
    manifest = schema.new_manifest(
        "arch-4",
        slots=[schema.kms_slot("daily-kms", kms, master_key)],
    )
    with pytest.raises(UnwrapError):
        unwrap_master(manifest, kms=FakeKMS())


def test_runner_restores_a_kms_manifest(kms, master_key, tmp_path):
    store = FakeArchiveStore()
    store.put("arch-5", b"backup payload", master_key)
    manifest = schema.new_manifest(
        "arch-5", slots=[schema.kms_slot("daily-kms", kms, master_key)]
    )
    path = tmp_path / "manifest.json"
    M.write(manifest, path)

    runner = Runner(store, kms=kms)
    destination = tmp_path / "restored.bin"
    runner.restore(path, destination)
    assert destination.read_bytes() == b"backup payload"


def test_runner_restores_a_passphrase_manifest(master_key, tmp_path):
    store = FakeArchiveStore()
    store.put("arch-6", b"passphrase payload", master_key)
    manifest = schema.new_manifest(
        "arch-6",
        slots=[
            schema.kms_slot(
                "daily-kms",
                _kms_with_key("daily-kms"),
                master_key,
            ),
            schema.passphrase_slot("ops-phrase", "correct horse", master_key),
        ],
    )
    path = tmp_path / "manifest.json"
    M.write(manifest, path)

    runner = Runner(store, kms=_kms_with_key("daily-kms"))
    destination = tmp_path / "restored.bin"
    runner.restore(path, destination, passphrase="correct horse")
    assert destination.read_bytes() == b"passphrase payload"


def test_cache_returns_a_stored_master_key(master_key):
    cache = MasterKeyCache()
    cache.put("arch-7", "sha256:abc", "daily-kms", master_key)
    assert cache.get("arch-7", "sha256:abc", "daily-kms") == master_key
    assert cache.get("arch-7", "sha256:other", "daily-kms") is None


def test_cache_invalidate_archive_drops_its_entries(master_key):
    cache = MasterKeyCache()
    cache.put("arch-8", "sha256:abc", "daily-kms", master_key)
    cache.put("arch-8", "sha256:def", "ops-phrase", master_key)
    cache.put("arch-9", "sha256:ghi", "daily-kms", master_key)
    assert cache.invalidate_archive("arch-8") == 2
    assert len(cache) == 1
    assert cache.get("arch-8", "sha256:abc", "daily-kms") is None
