from datetime import date, datetime, time, timezone
from decimal import Decimal

import pytest

from avrores import DecodeError, decode, parse_schema


def test_date_logical_type():
    from avrores import encode_long

    schema = parse_schema({"type": "int", "logicalType": "date"})
    assert decode(schema, b"\x00") == date(1970, 1, 1)
    assert decode(schema, b"\x02") == date(1970, 1, 2)
    days = (date(2024, 1, 1) - date(1970, 1, 1)).days
    assert decode(schema, encode_long(days)) == date(2024, 1, 1)


def test_time_millis_logical_type():
    schema = parse_schema({"type": "int", "logicalType": "time-millis"})
    payload = b"\x00"  # zero
    assert decode(schema, b"\x00") == time(0, 0, 0)
    # 1_000 ms = 1 second
    from avrores import encode_long

    assert decode(schema, encode_long(1_000)) == time(0, 0, 1)


def test_timestamp_millis_logical_type():
    schema = parse_schema({"type": "long", "logicalType": "timestamp-millis"})
    from avrores import encode_long

    assert decode(schema, encode_long(0)) == datetime(1970, 1, 1, tzinfo=timezone.utc)
    assert decode(schema, encode_long(1_000)) == datetime(
        1970, 1, 1, 0, 0, 1, tzinfo=timezone.utc
    )


def test_decimal_on_bytes_positive():
    schema = parse_schema(
        {"type": "bytes", "logicalType": "decimal", "precision": 6, "scale": 0}
    )
    from avrores import encode_bytes

    # unscaled 12345 at scale 0
    payload = encode_bytes((12345).to_bytes(2, "big"))
    assert decode(schema, payload) == Decimal("12345")


def test_decimal_on_fixed():
    schema = parse_schema(
        {
            "type": "fixed",
            "name": "Price",
            "size": 4,
            "logicalType": "decimal",
            "precision": 9,
            "scale": 0,
        }
    )
    assert decode(schema, (123456).to_bytes(4, "big")) == Decimal("123456")


def test_decimal_precision_violation_raises():
    schema = parse_schema(
        {"type": "bytes", "logicalType": "decimal", "precision": 3, "scale": 0}
    )
    from avrores import encode_bytes

    payload = encode_bytes((12345).to_bytes(2, "big"))
    with pytest.raises(DecodeError):
        decode(schema, payload)


def test_decimal_rejects_scale_above_precision():
    from avrores import SchemaError

    with pytest.raises(SchemaError):
        parse_schema(
            {"type": "bytes", "logicalType": "decimal", "precision": 2, "scale": 3}
        )


def test_uuid_logical_type_returns_string():
    schema = parse_schema({"type": "string", "logicalType": "uuid"})
    from avrores import encode_string

    text = "8b1c4d0e-1111-4c3b-9a5e-1f2d3c4b5a69"
    assert decode(schema, encode_string(text)) == text


def test_date_out_of_range_raises():
    schema = parse_schema({"type": "int", "logicalType": "date"})
    with pytest.raises(DecodeError):
        decode(schema, b"\xfe\xff\xff\xff\x1f")
