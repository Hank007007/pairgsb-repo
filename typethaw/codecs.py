"""Type-tag registry and the built-in codecs.

Frames carry a type tag; the registry maps a tag to the codec that turns the
payload into a record. See ``docs/frame-format.md`` §7.

Built-in codecs are installed when this module is imported. Plugins call
``register`` during startup.
"""

from __future__ import annotations

import json
from typing import Protocol

from .budget import Budget
from .errors import CodecNotFound, DuplicateCodec, PayloadError
from .record import Record, parse_record


class Codec(Protocol):
    """A codec turns a frame payload into a decoded value."""

    tag: bytes

    def decode(self, payload: bytes, budget: Budget) -> object:
        """Decode ``payload`` under ``budget``."""


class RecordCodec:
    """Decode a payload as a record (``docs/frame-format.md`` §4)."""

    def __init__(self, tag: bytes) -> None:
        self.tag = tag

    def decode(self, payload: bytes, budget: Budget) -> Record:
        return parse_record(payload, budget, check_ratio=True)

    def __repr__(self) -> str:
        return f"RecordCodec({self.tag!r})"


class RawCodec:
    """Return the payload bytes unchanged."""

    def __init__(self, tag: bytes) -> None:
        self.tag = tag

    def decode(self, payload: bytes, budget: Budget) -> bytes:
        return payload

    def __repr__(self) -> str:
        return f"RawCodec({self.tag!r})"


class JsonCodec:
    """Decode a UTF-8 JSON payload."""

    def __init__(self, tag: bytes) -> None:
        self.tag = tag

    def decode(self, payload: bytes, budget: Budget) -> object:
        try:
            text = payload.decode("utf-8")
        except UnicodeDecodeError as exc:
            raise PayloadError(f"json payload is not valid utf-8: {exc}")
        try:
            return json.loads(text)
        except json.JSONDecodeError as exc:
            raise PayloadError(f"json payload is not valid json: {exc}")

    def __repr__(self) -> str:
        return f"JsonCodec({self.tag!r})"


BUILTIN_TAGS = (b"trusted", b"raw", b"json")

_registry: dict[bytes, Codec] = {}


def register(tag: bytes, codec: Codec) -> None:
    """Register ``codec`` under ``tag``."""
    if not isinstance(tag, (bytes, bytearray)):
        raise TypeError("type tags are bytes")
    _registry[bytes(tag).lower()] = codec


def resolve(tag: bytes) -> Codec:
    """Return the codec registered for ``tag``."""
    try:
        return _registry[tag.lower()]
    except KeyError:
        raise CodecNotFound(f"no codec registered for tag {tag!r}") from None


def registered_tags() -> tuple[bytes, ...]:
    """Return the tags currently registered, sorted."""
    return tuple(sorted(_registry))


def _install_builtins() -> None:
    register(b"trusted", RecordCodec(b"trusted"))
    register(b"raw", RawCodec(b"raw"))
    register(b"json", JsonCodec(b"json"))


_install_builtins()
