"""Tests for the persistent-reference opcodes."""

import io
import pickle

import pytest

from pkg.intake.loader import load_blob


class _Anchor:
    """Helper dumped as a persistent reference by the tests below."""

    def __init__(self, pid):
        self.pid = pid

    def __reduce__(self):
        return (dict, ())


def _dump_with_persistent(obj, protocol=4):
    buffer = io.BytesIO()

    def persistent_id(value):
        if isinstance(value, _Anchor):
            return value.pid
        return None

    pickler = pickle.Pickler(buffer, protocol=protocol)
    pickler.persistent_id = persistent_id
    pickler.dump(obj)
    return buffer.getvalue()


def test_registered_persistent_id_is_resolved(settings):
    blob = _dump_with_persistent([1, _Anchor("tenant")])
    assert load_blob(blob, settings=settings) == [1, "default"]


def test_registered_persistent_id_inside_dict(settings):
    blob = _dump_with_persistent({"shard": _Anchor("shard")})
    assert load_blob(blob, settings=settings) == {"shard": "shard-0"}


def test_persistent_id_at_top_level(settings):
    blob = _dump_with_persistent(_Anchor("tenant"))
    assert load_blob(blob, settings=settings) == "default"


@pytest.mark.parametrize("protocol", [2, 4, 5])
def test_persistent_round_trip_across_protocols(protocol, settings):
    blob = _dump_with_persistent([_Anchor("tenant"), _Anchor("shard")], protocol=protocol)
    assert load_blob(blob, settings=settings) == ["default", "shard-0"]
