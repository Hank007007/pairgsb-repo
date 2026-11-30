import io

import pytest

from avrores import DecodeError, decode, encode_long
from avrores.schema import parse_schema


@pytest.mark.parametrize(
    "value",
    [0, 1, -1, 2, -2, 63, 64, -64, -65, 1234567, -1234567, 2**31 - 1, -(2**31)],
)
def test_long_round_trip(value):
    encoded = encode_long(value)
    assert decode(parse_schema({"type": "long"}), encoded) == value


def test_int_promoted_to_long_keeps_value():
    schema = parse_schema("long")
    assert decode(schema, encode_long(42)) == 42


def test_string_round_trip():
    schema = parse_schema("string")
    from avrores import encode_string

    assert decode(schema, encode_string("hello")) == "hello"


def test_bytes_round_trip():
    schema = parse_schema("bytes")
    from avrores import encode_bytes

    assert decode(schema, encode_bytes(b"\x00\xff")) == b"\x00\xff"


def test_truncated_long_raises():
    schema = parse_schema("long")
    with pytest.raises(DecodeError):
        decode(schema, b"\x80\x80")


def test_union_returns_selected_branch():
    schema = parse_schema(["null", "string"])
    payload = encode_long(1) + b"\x0ahello"
    value = decode(schema, payload)
    assert value.value == "hello"
    assert value.branch.kind == "string"


def test_array_of_ints_round_trip():
    schema = parse_schema({"type": "array", "items": "int"})
    payload = encode_long(3) + encode_long(1) + encode_long(2) + encode_long(3) + b"\x00"
    assert decode(schema, payload) == [1, 2, 3]


def test_negative_block_count_in_array():
    schema = parse_schema({"type": "array", "items": "int"})
    block_size = len(encode_long(5) + encode_long(6))
    payload = (
        encode_long(-2)
        + encode_long(block_size)
        + encode_long(5)
        + encode_long(6)
        + b"\x00"
    )
    assert decode(schema, payload) == [5, 6]


def test_enum_out_of_range_raises():
    schema = parse_schema(
        {"type": "enum", "name": "Colour", "symbols": ["RED", "GREEN"]}
    )
    with pytest.raises(DecodeError):
        decode(schema, encode_long(7))


def test_record_decodes_all_fields():
    schema = parse_schema(
        {
            "type": "record",
            "name": "Point",
            "fields": [
                {"name": "x", "type": "int"},
                {"name": "y", "type": "int"},
            ],
        }
    )
    payload = encode_long(3) + encode_long(-4)
    assert decode(schema, payload) == {"x": 3, "y": -4}


def test_nested_record_depth_counts():
    innermost = {"type": "record", "name": "Leaf", "fields": []}
    nested = innermost
    for index in range(3):
        nested = {
            "type": "record",
            "name": "Node%d" % index,
            "fields": [{"name": "child", "type": nested}],
        }
    schema = parse_schema(nested)
    payload = b""
    value = decode(schema, payload, max_depth=10)
    assert "child" in value


def test_decode_accepts_file_like_stream():
    schema = parse_schema("int")
    assert decode(schema, io.BytesIO(encode_long(9))) == 9


def test_decode_stops_at_depth_limit():
    nested = {"type": "record", "name": "Leaf", "fields": []}
    for index in range(4):
        nested = {
            "type": "record",
            "name": "Wrap%d" % index,
            "fields": [{"name": "inner", "type": nested}],
        }
    schema = parse_schema(nested)
    with pytest.raises(DecodeError):
        decode(schema, b"", max_depth=2)
