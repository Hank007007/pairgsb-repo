"""Helpers for building frames in tests."""

from __future__ import annotations

import zlib


def encode_varint(value: int) -> bytes:
    """Encode ``value`` as a shortest-form unsigned varint."""
    if value < 0:
        raise ValueError("varints are unsigned")
    out = bytearray()
    while True:
        byte = value & 0x7F
        value >>= 7
        if value:
            out.append(byte | 0x80)
        else:
            out.append(byte)
            return bytes(out)


def field_varint(field_id: int, value: int) -> bytes:
    return encode_varint(field_id) + encode_varint(0) + encode_varint(value)


def field_bytes(field_id: int, value: bytes) -> bytes:
    return (
        encode_varint(field_id)
        + encode_varint(1)
        + encode_varint(len(value))
        + value
    )


def field_fixed64(field_id: int, value: int) -> bytes:
    return (
        encode_varint(field_id)
        + encode_varint(4)
        + value.to_bytes(8, "little")
    )


def field_record(field_id: int, child: bytes) -> bytes:
    return encode_varint(field_id) + encode_varint(2) + child + b"\x00\x00"


def field_compressed(field_id: int, child: bytes) -> bytes:
    compressed = zlib.compress(child, 9)
    return (
        encode_varint(field_id)
        + encode_varint(3)
        + encode_varint(len(child))
        + encode_varint(len(compressed))
        + compressed
    )


def frame(tag: bytes, payload: bytes) -> bytes:
    """Build one frame: varint length, varint tag length, tag, payload."""
    body = encode_varint(len(tag)) + tag + payload
    return encode_varint(len(body)) + body
