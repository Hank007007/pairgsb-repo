"""End-to-end intake tests through ``load_blob`` and ``load_file``."""

import pickle

import pytest

from pkg.intake import load_blob, load_file


def test_load_file_reads_from_disk(tmp_path, settings):
    path = tmp_path / "blob.pkl"
    path.write_bytes(pickle.dumps({"k": [1, 2, 3]}, protocol=4))
    assert load_file(str(path), settings=settings) == {"k": [1, 2, 3]}


def test_load_blob_accepts_bytearray(settings):
    blob = bytearray(pickle.dumps([1, 2], protocol=2))
    assert load_blob(blob, settings=settings) == [1, 2]


def test_load_blob_reads_default_config():
    assert load_blob(pickle.dumps({"n": 1}, protocol=4)) == {"n": 1}


def test_load_blob_honours_custom_settings(tmp_path):
    path = tmp_path / "allowlist.yaml"
    path.write_text("allow:\n  - datetime.date\npersistent: {}\n", encoding="utf-8")
    from pkg.intake.loader import load_settings

    settings = load_settings(path)
    assert load_blob(pickle.dumps([1, 2], protocol=4), settings=settings) == [1, 2]


def test_large_container_round_trip(settings):
    value = list(range(1000))
    assert load_blob(pickle.dumps(value, protocol=4), settings=settings) == value


def test_deeply_nested_round_trip(settings):
    value = inner = {}
    for index in range(40):
        child = {}
        inner["k%d" % index] = child
        inner = child
    inner["leaf"] = "done"
    assert load_blob(pickle.dumps(value, protocol=4), settings=settings) == value


@pytest.mark.parametrize("protocol", [0, 2, 4, 5])
def test_document_example_round_trip(protocol, settings):
    payload = {"event": "cache-write", "shard": 3, "ok": True, "ids": [7, 8, 9]}
    assert load_blob(pickle.dumps(payload, protocol=protocol), settings=settings) == payload
