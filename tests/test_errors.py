"""Tests for malformed input and for the shape of error messages."""

import pickle

import pytest

from pkg.errors import IntakeError, OpcodeError, PolicyError
from pkg.intake.loader import load_blob


def test_truncated_blob_is_reported(settings):
    blob = pickle.dumps({"a": 1, "b": [1, 2, 3]}, protocol=4)
    with pytest.raises(IntakeError):
        load_blob(blob[: len(blob) // 2], settings=settings)


def test_blob_without_stop_is_reported(settings):
    blob = pickle.dumps([1, 2, 3], protocol=2)
    with pytest.raises(IntakeError):
        load_blob(blob[:-1], settings=settings)


def test_unknown_opcode_is_reported(settings):
    with pytest.raises(OpcodeError):
        load_blob(b"\x80\x04\xff.", settings=settings)


def test_invalid_proto_version_is_reported(settings):
    with pytest.raises(OpcodeError):
        load_blob(b"\x80\x63.", settings=settings)


def test_empty_blob_is_reported(settings):
    with pytest.raises(IntakeError):
        load_blob(b"", settings=settings)


def test_non_bytes_input_is_rejected(settings):
    with pytest.raises(TypeError):
        load_blob("not bytes", settings=settings)


def test_unimportable_module_is_refused(settings):
    blob = b"cno_such_module\nThing\n."
    with pytest.raises(PolicyError) as info:
        load_blob(blob, settings=settings)
    assert "no_such_module" not in str(info.value)


def test_missing_attribute_is_refused(settings):
    blob = b"cdatetime\nno_such_member\n."
    with pytest.raises(PolicyError) as info:
        load_blob(blob, settings=settings)
    assert "no_such_member" not in str(info.value)


def test_dotted_member_is_refused(settings):
    blob = b"cdatetime\ndate.max\n."
    with pytest.raises(PolicyError):
        load_blob(blob, settings=settings)


def test_error_message_has_no_payload_bytes(settings):
    blob = b"cno_such_module\nThing\n."
    with pytest.raises(PolicyError) as info:
        load_blob(blob, settings=settings)
    message = str(info.value)
    assert "no_such_module" not in message
    assert "Thing" not in message


def test_policy_error_is_an_intake_error():
    assert issubclass(PolicyError, IntakeError)
    assert issubclass(OpcodeError, IntakeError)
