import io

import pytest

from typethaw import TruncatedFrame
from typethaw.framing import read_frame, read_varint, read_varint_from_bytes
from tests.helpers import encode_varint, frame


@pytest.mark.parametrize("value", [0, 1, 2, 127, 128, 300, 16383, 16384])
def test_read_varint_round_trips_short_values(value):
    stream = io.BytesIO(encode_varint(value))
    assert read_varint(stream) == value
    assert stream.read() == b""


def test_read_varint_consumes_only_its_own_bytes():
    stream = io.BytesIO(encode_varint(300) + b"\xff")
    assert read_varint(stream) == 300
    assert stream.read() == b"\xff"


def test_read_varint_from_bytes_returns_value_and_offset():
    data = encode_varint(999) + b"tail"
    value, offset = read_varint_from_bytes(data, 0)
    assert value == 999
    assert data[offset:] == b"tail"


def test_read_varint_truncated():
    with pytest.raises(TruncatedFrame):
        read_varint(io.BytesIO(b"\x80"))


def test_read_varint_multi_byte_value():
    stream = io.BytesIO(encode_varint(1 << 20))
    assert read_varint(stream) == 1 << 20


def test_read_frame_returns_tag_and_payload():
    raw = frame(b"raw", b"payload")
    tag, payload = read_frame(io.BytesIO(raw))
    assert tag == b"raw"
    assert payload == b"payload"


def test_read_frame_on_empty_stream_returns_none():
    assert read_frame(io.BytesIO(b"")) is None


def test_read_frame_truncated_payload():
    raw = frame(b"raw", b"payload")
    with pytest.raises(TruncatedFrame):
        read_frame(io.BytesIO(raw[:-2]))


def test_read_frame_two_frames_back_to_back():
    stream = io.BytesIO(frame(b"raw", b"one") + frame(b"json", b"{}"))
    first = read_frame(stream)
    second = read_frame(stream)
    third = read_frame(stream)
    assert first == (b"raw", b"one")
    assert second == (b"json", b"{}")
    assert third is None
