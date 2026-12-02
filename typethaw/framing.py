"""Reading unsigned varints and length-prefixed frames from a stream."""

from __future__ import annotations

from typing import BinaryIO

from .errors import FrameTooLarge, TruncatedFrame

def read_varint(stream: BinaryIO) -> int:
    """Read one unsigned varint from ``stream`` and return its value.

    Exactly as many bytes as the encoding occupies are consumed.
    """
    value = 0
    shift = 0
    while True:
        raw = stream.read(1)
        if not raw:
            raise TruncatedFrame("stream ended inside a varint")
        byte = raw[0]
        value |= (byte & 0x7F) << shift
        if not byte & 0x80:
            return value
        shift += 7


def read_varint_from_bytes(data: bytes, offset: int = 0) -> tuple[int, int]:
    """Read a varint from an in-memory buffer.

    Returns ``(value, next_offset)``.
    """
    value = 0
    shift = 0
    pos = offset
    while True:
        if pos >= len(data):
            raise TruncatedFrame("buffer ended inside a varint")
        byte = data[pos]
        pos += 1
        value |= (byte & 0x7F) << shift
        if not byte & 0x80:
            return value, pos
        shift += 7


def _read_varint_after_first(byte: int, stream: BinaryIO) -> tuple[int, int]:
    """Finish a varint whose first byte is already known.

    Returns ``(value, total_bytes_read_including_the_first)``.
    """
    value = byte & 0x7F
    count = 1
    if not byte & 0x80:
        return value, count
    shift = 7
    while True:
        raw = stream.read(1)
        if not raw:
            raise TruncatedFrame("stream ended inside a varint")
        b = raw[0]
        count += 1
        value |= (b & 0x7F) << shift
        if not b & 0x80:
            return value, count
        shift += 7


def read_frame(
    stream: BinaryIO, max_frame_bytes: int | None = None
) -> tuple[bytes, bytes] | None:
    """Read one frame and return ``(type_tag, payload)``.

    Returns ``None`` at a clean end of stream. When ``max_frame_bytes`` is
    given, frames whose total wire size exceeds it are rejected before the
    payload is read.
    """
    first = stream.read(1)
    if not first:
        return None
    length, prefix_bytes = _read_varint_after_first(first[0], stream)
    if max_frame_bytes is not None and length + prefix_bytes > max_frame_bytes:
        raise FrameTooLarge(
            f"frame of {length + prefix_bytes} bytes exceeds limit "
            f"{max_frame_bytes}"
        )
    body = stream.read(length)
    if len(body) != length:
        raise TruncatedFrame(
            f"frame announced {length} bytes but only {len(body)} are present"
        )
    tag_length, offset = read_varint_from_bytes(body, 0)
    if tag_length > len(body) - offset:
        raise TruncatedFrame("type tag runs past the end of the frame")
    tag = body[offset:offset + tag_length]
    payload = body[offset + tag_length:]
    return tag, payload
