"""Binary decoding primitives shared by the resolution layer.

The functions here operate on ``io.BytesIO``-like streams and implement the
Avro binary encoding for the primitive types plus the framing of collections
and unions.  ``_RawDecoder`` walks a parsed writer schema and produces plain
Python values; :func:`decode` is the bounded entry point.
"""

from __future__ import annotations

import io
import struct

from .schema import NAMED_KINDS

DEFAULT_MAX_DEPTH = 64


class DecodeError(ValueError):
    """Raised when a byte stream cannot be decoded according to its schema."""


def read_long(stream):
    """Read a zig-zag encoded variable-length integer from ``stream``."""
    value = 0
    shift = 0
    for byte_index in range(9):
        byte = stream.read(1)
        if not byte:
            raise DecodeError("unexpected end of stream while reading a long")
        current = byte[0]
        value |= (current & 0x7F) << shift
        if not current & 0x80:
            return (value >> 1) ^ -(value & 1)
        shift += 7
    byte = stream.read(1)
    if not byte:
        raise DecodeError("unexpected end of stream while reading a long")
    current = byte[0]
    if current & 0x80:
        raise DecodeError("long encoding is longer than 10 bytes")
    if current & 0x7E:
        raise DecodeError("long value does not fit in 64 bits")
    value |= (current & 0x7F) << shift
    return (value >> 1) ^ -(value & 1)


def read_int(stream):
    """Read a zig-zag integer and verify it fits in a signed 32-bit ``int``."""
    value = read_long(stream)
    if value < -(1 << 31) or value > (1 << 31) - 1:
        raise DecodeError("int value %r is outside the 32-bit range" % (value,))
    return value


def read_bytes(stream):
    """Read a length-prefixed byte string."""
    length = read_long(stream)
    if length < 0:
        raise DecodeError("negative byte string length")
    data = stream.read(length)
    if len(data) != length:
        raise DecodeError("unexpected end of stream while reading bytes")
    return data


def read_string(stream):
    return read_bytes(stream).decode("utf-8")


def read_float(stream):
    data = stream.read(4)
    if len(data) != 4:
        raise DecodeError("unexpected end of stream while reading a float")
    return struct.unpack("<f", data)[0]


def read_double(stream):
    data = stream.read(8)
    if len(data) != 8:
        raise DecodeError("unexpected end of stream while reading a double")
    return struct.unpack("<d", data)[0]


def read_boolean(stream):
    byte = stream.read(1)
    if not byte:
        raise DecodeError("unexpected end of stream while reading a boolean")
    return byte[0] != 0


def read_fixed(stream, size):
    data = stream.read(size)
    if len(data) != size:
        raise DecodeError("unexpected end of stream while reading fixed data")
    return data


def read_union_index(stream, branch_count):
    """Read the branch index of a union value written to ``stream``.

    ``branch_count`` is the number of branches declared by the writer-side
    union schema.
    """
    index = read_long(stream)
    if index < 0 or index >= branch_count:
        raise DecodeError(
            "union branch index %r is out of range for %d branches"
            % (index, branch_count)
        )
    return index


def encode_long(value):
    """Encode an integer using the zig-zag variable-length form."""
    unsigned = ((value << 1) ^ (value >> 63)) & 0xFFFFFFFFFFFFFFFF
    out = bytearray()
    while True:
        byte = unsigned & 0x7F
        unsigned >>= 7
        if unsigned:
            out.append(byte | 0x80)
        else:
            out.append(byte)
            return bytes(out)


def encode_bytes(data):
    return encode_long(len(data)) + data


def encode_string(text):
    return encode_bytes(text.encode("utf-8"))


class UnionValue:
    """A raw union value paired with the branch schema that produced it."""

    __slots__ = ("branch", "value")

    def __init__(self, branch, value):
        self.branch = branch
        self.value = value

    def __repr__(self):
        return "UnionValue(%r, %r)" % (self.branch, self.value)


class _RawDecoder:
    """Decode bytes using exactly the writer schema that produced them.

    ``max_depth`` bounds how many record, union, array and map levels may
    be nested; ``None`` leaves the walk unbounded.
    """

    def __init__(self, max_depth=None):
        self.max_depth = max_depth

    def check_depth(self, depth):
        if self.max_depth is not None and depth > self.max_depth:
            raise DecodeError(
                "decoding exceeded the maximum depth of %d" % (self.max_depth,)
            )

    def decode_value(self, schema, stream, depth=0):
        self.check_depth(depth)
        kind = schema.kind
        if kind == "null":
            return None
        if kind == "boolean":
            return read_boolean(stream)
        if kind == "int":
            return _apply_logical_int(schema, read_int(stream))
        if kind == "long":
            return _apply_logical_long(schema, read_long(stream))
        if kind == "float":
            return read_float(stream)
        if kind == "double":
            return read_double(stream)
        if kind == "bytes":
            return _apply_logical_bytes(schema, read_bytes(stream))
        if kind == "string":
            return read_string(stream)
        if kind == "fixed":
            return _apply_logical_bytes(schema, read_fixed(stream, schema.size))
        if kind == "enum":
            return self._read_enum(schema, stream)
        if kind == "array":
            return self._read_array(schema, stream, depth)
        if kind == "map":
            return self._read_map(schema, stream, depth)
        if kind == "union":
            return self._read_union(schema, stream, depth)
        if kind == "record":
            return self._read_record(schema, stream, depth)
        raise DecodeError("cannot decode unknown schema kind %r" % (kind,))

    def _read_union(self, schema, stream, depth):
        index = read_union_index(stream, len(schema.branches))
        branch = schema.branches[index]
        return UnionValue(branch, self.decode_value(branch, stream, depth + 1))

    def _read_enum(self, schema, stream):
        index = read_long(stream)
        if index < 0 or index >= len(schema.symbols):
            raise DecodeError(
                "enum index %r is out of range for %r" % (index, schema.fullname)
            )
        return schema.symbols[index]

    def _read_record(self, schema, stream, depth):
        return {
            field.name: self.decode_value(field.schema, stream, depth + 1)
            for field in schema.fields
        }

    def _read_array(self, schema, stream, depth):
        items = []
        while True:
            count = read_long(stream)
            if count == 0:
                return items
            if count < 0:
                count = -count
                read_long(stream)  # block byte size; not needed for decoding
            for _ in range(count):
                items.append(self.decode_value(schema.items, stream, depth + 1))

    def _read_map(self, schema, stream, depth):
        values = {}
        while True:
            count = read_long(stream)
            if count == 0:
                return values
            if count < 0:
                count = -count
                read_long(stream)  # block byte size; not needed for decoding
            for _ in range(count):
                key = read_string(stream)
                values[key] = self.decode_value(schema.values, stream, depth + 1)


def _apply_logical_int(schema, value):
    from . import logical

    if schema.logical_type == "date":
        return logical.decode_date(value)
    if schema.logical_type == "time-millis":
        return logical.decode_time_millis(value)
    return value


def _apply_logical_long(schema, value):
    from . import logical

    if schema.logical_type == "time-micros":
        return logical.decode_time_micros(value)
    if schema.logical_type == "timestamp-millis":
        return logical.decode_timestamp_millis(value)
    if schema.logical_type == "timestamp-micros":
        return logical.decode_timestamp_micros(value)
    return value


def _apply_logical_bytes(schema, data):
    from . import logical

    if schema.logical_type == "decimal":
        return logical.decode_decimal(data, schema.scale, schema.precision)
    return data


def decode(schema, data, max_depth=DEFAULT_MAX_DEPTH):
    """Decode ``data`` against ``schema`` with a bounded nesting depth."""
    stream = io.BytesIO(data) if isinstance(data, (bytes, bytearray)) else data
    return _RawDecoder(max_depth=max_depth).decode_value(schema, stream)
