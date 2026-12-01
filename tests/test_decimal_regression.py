from decimal import Decimal

import pytest

from avrores import DecodeError, decode, encode_bytes, parse_schema


def bytes_decimal(precision, scale):
    return parse_schema(
        {
            "type": "bytes",
            "logicalType": "decimal",
            "precision": precision,
            "scale": scale,
        }
    )


def fixed_decimal(size, precision, scale):
    return parse_schema(
        {
            "type": "fixed",
            "name": "Price",
            "size": size,
            "logicalType": "decimal",
            "precision": precision,
            "scale": scale,
        }
    )


def test_negative_bytes_decimal_uses_twos_complement():
    schema = bytes_decimal(9, 2)
    assert decode(schema, encode_bytes(b"\xcf\xc7")) == Decimal("-123.45")


def test_positive_bytes_decimal_keeps_value():
    schema = bytes_decimal(9, 2)
    payload = encode_bytes((12345).to_bytes(2, "big"))
    assert decode(schema, payload) == Decimal("123.45")


def test_scale_is_applied_to_decimal():
    schema = bytes_decimal(9, 2)
    payload = encode_bytes((5).to_bytes(1, "big"))
    assert decode(schema, payload) == Decimal("0.05")


def test_negative_fixed_decimal_is_sign_extended():
    schema = fixed_decimal(4, 9, 2)
    payload = (-12345).to_bytes(4, "big", signed=True)
    assert decode(schema, payload) == Decimal("-123.45")


def test_fixed_decimal_zero_scales():
    schema = fixed_decimal(2, 5, 2)
    assert decode(schema, (0).to_bytes(2, "big")) == Decimal("0.00")


def test_negative_decimal_precision_violation_raises():
    schema = fixed_decimal(4, 9, 2)
    payload = (-1234567890).to_bytes(4, "big", signed=True)
    with pytest.raises(DecodeError):
        decode(schema, payload)


def test_negative_decimal_inside_record_field():
    writer = {
        "type": "record",
        "name": "Order",
        "fields": [
            {
                "name": "amount",
                "type": {
                    "type": "bytes",
                    "logicalType": "decimal",
                    "precision": 9,
                    "scale": 2,
                },
            }
        ],
    }
    schema = parse_schema(writer)
    payload = encode_bytes(b"\xcf\xc7")
    assert decode(schema, payload) == {"amount": Decimal("-123.45")}
