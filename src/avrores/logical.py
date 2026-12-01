"""Conversions between Avro logical types and Python values.

Every helper accepts the raw decoded value and returns the Python value that
readers of the schema expect.  Values that cannot be represented under the
declared logical annotation raise :class:`~avrores.decode.DecodeError`.
"""

from __future__ import annotations

from datetime import date, datetime, time, timedelta, timezone
from decimal import Decimal

from .decode import DecodeError

_EPOCH_DATE = date(1970, 1, 1)
_EPOCH_DATETIME = datetime(1970, 1, 1, tzinfo=timezone.utc)


def _check_range(name, value, low, high):
    if value < low or value > high:
        raise DecodeError(
            "%s value %r is outside the representable range" % (name, value)
        )


def decode_date(value):
    """Decode an int number of days since the Unix epoch."""
    _check_range("date", value, -719162, 2932896)
    return _EPOCH_DATE + timedelta(days=value)


def decode_time_millis(value):
    """Decode an int number of milliseconds after midnight."""
    _check_range("time-millis", value, 0, 86_399_999)
    return time(
        value // 3_600_000,
        (value // 60_000) % 60,
        (value // 1_000) % 60,
        (value % 1_000) * 1_000,
    )


def decode_time_micros(value):
    """Decode a long number of microseconds after midnight."""
    _check_range("time-micros", value, 0, 86_399_999_999)
    return time(
        value // 3_600_000_000,
        (value // 60_000_000) % 60,
        (value // 1_000_000) % 60,
        value % 1_000_000,
    )


def decode_timestamp_millis(value):
    """Decode a long number of milliseconds since the Unix epoch, UTC."""
    return _EPOCH_DATETIME + timedelta(milliseconds=value)


def decode_timestamp_micros(value):
    """Decode a long number of microseconds since the Unix epoch, UTC."""
    return _EPOCH_DATETIME + timedelta(microseconds=value)


def decode_decimal(data, scale, precision):
    """Decode a big-endian two's complement payload into a scaled Decimal."""
    unscaled = int.from_bytes(data, byteorder="big", signed=True)
    digits = len(str(abs(unscaled)))
    if unscaled != 0 and digits > precision:
        raise DecodeError(
            "decimal value has %d digits, more than precision %d"
            % (digits, precision)
        )
    return Decimal(unscaled).scaleb(-scale)


def encode_decimal(value, scale):
    """Encode a decimal as the minimal big-endian two's complement payload."""
    quantized = Decimal(value).scaleb(scale)
    unscaled = int(quantized.to_integral_value())
    if unscaled == 0:
        return b"\x00"
    length = (unscaled.bit_length() + 8) // 8
    return unscaled.to_bytes(length, byteorder="big", signed=True)
