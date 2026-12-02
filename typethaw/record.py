"""Parsing of record payloads and nested records.

A record is a sequence of fields; see ``docs/frame-format.md`` §4. Nested
records and compressed blocks are parsed with the budget carried by the parse.
"""

from __future__ import annotations

import zlib
from dataclasses import dataclass, field

from .budget import Budget
from .errors import PayloadError
from .framing import read_varint_from_bytes

KIND_VARINT = 0
KIND_BYTES = 1
KIND_RECORD = 2
KIND_COMPRESSED = 3
KIND_FIXED64 = 4


@dataclass
class Record:
    """A decoded record.

    ``fields`` maps field id to value. Values are integers for kinds 0 and 4,
    ``bytes`` for kind 1, and nested ``Record`` objects for kinds 2 and 3.
    ``depth`` is the nesting depth at which the record was parsed.
    """

    fields: dict[int, object] = field(default_factory=dict)
    depth: int = 1

    def get(self, field_id: int, default=None):
        return self.fields.get(field_id, default)

    def __len__(self) -> int:
        return len(self.fields)


@dataclass
class _Frame:
    """One record being parsed, on the explicit parse stack.

    ``shared`` is true when ``data`` is the parent's buffer, so the parent's
    position has to be advanced when this frame finishes. ``bounded`` is true
    when the buffer is a record's complete byte range, in which case reaching
    its end ends the record.
    """

    data: bytes
    pos: int
    budget: Budget
    record: Record
    parent_field: int | None
    check_ratio: bool
    shared: bool
    bounded: bool


def _take(data: bytes, pos: int, count: int, what: str) -> tuple[bytes, int]:
    end = pos + count
    if end > len(data):
        raise PayloadError(f"{what} runs past the end of the payload")
    return data[pos:end], end


def _child_budget(parent: Budget) -> Budget:
    child = Budget(
        max_depth=parent.max_depth,
        max_elements=parent.max_elements,
        max_decompress_ratio=parent.max_decompress_ratio,
    )
    child.enter()
    return child


def _push_child(
    stack: list[_Frame],
    data: bytes,
    pos: int,
    parent: _Frame,
    parent_field: int,
    shared: bool,
    bounded: bool,
) -> None:
    budget = _child_budget(parent.budget)
    stack.append(
        _Frame(
            data=data,
            pos=pos,
            budget=budget,
            record=Record(fields={}, depth=budget.depth),
            parent_field=parent_field,
            check_ratio=False,
            shared=shared,
            bounded=bounded,
        )
    )


def parse_record(data: bytes, budget: Budget, *, check_ratio: bool = False) -> Record:
    """Parse ``data`` as one record.

    ``budget`` carries the allowances for this record. ``check_ratio`` enables
    the decompression-ratio check for compressed blocks encountered directly in
    this record.
    """
    stack: list[_Frame] = [
        _Frame(
            data=data,
            pos=0,
            budget=budget,
            record=Record(fields={}, depth=budget.depth),
            parent_field=None,
            check_ratio=check_ratio,
            shared=False,
            bounded=True,
        )
    ]

    while True:
        frame = stack[-1]

        if frame.pos >= len(frame.data):
            if frame.bounded:
                if len(stack) == 1:
                    return frame.record
                _pop_child(stack)
                continue
            raise PayloadError("nested record ended without a terminator")

        field_id, frame.pos = read_varint_from_bytes(frame.data, frame.pos)
        kind, frame.pos = read_varint_from_bytes(frame.data, frame.pos)

        if field_id == 0 and kind == 0:
            if len(stack) == 1:
                return frame.record
            _pop_child(stack)
            continue

        frame.budget.count_element()

        if kind == KIND_VARINT:
            value, frame.pos = read_varint_from_bytes(frame.data, frame.pos)
        elif kind == KIND_BYTES:
            length, pos = read_varint_from_bytes(frame.data, frame.pos)
            raw, frame.pos = _take(frame.data, pos, length, "byte string")
            value = raw
        elif kind == KIND_RECORD:
            _push_child(
                stack,
                data=frame.data,
                pos=frame.pos,
                parent=frame,
                parent_field=field_id,
                shared=True,
                bounded=False,
            )
            continue
        elif kind == KIND_COMPRESSED:
            declared, pos = read_varint_from_bytes(frame.data, frame.pos)
            compressed_length, pos = read_varint_from_bytes(frame.data, pos)
            compressed, frame.pos = _take(
                frame.data, pos, compressed_length, "compressed block"
            )
            try:
                inflated = zlib.decompress(compressed)
            except zlib.error as exc:
                raise PayloadError(f"compressed block is not valid zlib data: {exc}")
            if frame.check_ratio:
                frame.budget.check_decompress_ratio(compressed_length, len(inflated))
            _push_child(
                stack,
                data=inflated,
                pos=0,
                parent=frame,
                parent_field=field_id,
                shared=False,
                bounded=True,
            )
            continue
        elif kind == KIND_FIXED64:
            raw, frame.pos = _take(frame.data, frame.pos, 8, "fixed-width value")
            value = int.from_bytes(raw, "little")
        else:
            raise PayloadError(f"unknown field kind {kind}")

        frame.record.fields[field_id] = value


def _pop_child(stack: list[_Frame]) -> None:
    finished = stack.pop()
    parent = stack[-1]
    if finished.shared:
        parent.pos = finished.pos
    parent.record.fields[finished.parent_field] = finished.record
