import pytest

from avrores import (
    DecodeError,
    SchemaRegistry,
    Resolver,
    decode,
    encode_long,
    parse_schema,
)


def test_long_longer_than_ten_bytes_raises():
    with pytest.raises(DecodeError):
        decode(parse_schema("long"), b"\xff" * 10 + b"\x7f")


def test_tenth_byte_overflow_raises():
    # tenth byte with payload bits beyond the single allowed sign bit
    payload = b"\xff" * 9 + bytes([0x02])
    with pytest.raises(DecodeError):
        decode(parse_schema("long"), payload)


@pytest.mark.parametrize("value", [-(2**63), 2**63 - 1, -1, 0, 1])
def test_valid_ten_byte_longs_still_decode(value):
    assert decode(parse_schema("long"), encode_long(value)) == value


def test_int_outside_32_bits_raises():
    with pytest.raises(DecodeError):
        decode(parse_schema("int"), encode_long(2**40))


def test_negative_int_outside_32_bits_raises():
    with pytest.raises(DecodeError):
        decode(parse_schema("int"), encode_long(-(2**40)))


@pytest.mark.parametrize("index", [-1, 3])
def test_raw_union_index_out_of_range_raises_decode_error(index):
    schema = parse_schema(["null", "string", "int"])
    payload = encode_long(index) + encode_long(1)
    with pytest.raises(DecodeError):
        decode(schema, payload)


def test_negative_union_index_does_not_wrap_around():
    schema = parse_schema(["null", "string", "int"])
    with pytest.raises(DecodeError):
        decode(schema, encode_long(-1))


def test_resolver_union_index_out_of_range_raises_decode_error():
    writer = {
        "type": "record",
        "name": "H",
        "fields": [{"name": "u", "type": ["null", "string"]}],
    }
    resolver = Resolver(parse_schema(writer), parse_schema(writer))
    # index 2 is not a valid writer branch
    payload = encode_long(2) + encode_long(0)
    with pytest.raises(DecodeError):
        resolver.decode(payload)


def recursive_schema():
    return {
        "type": "record",
        "name": "Node",
        "fields": [
            {"name": "value", "type": "int"},
            {"name": "next", "type": ["null", "Node"]},
        ],
    }


def nested_payload(levels):
    payload = b""
    for index in range(levels):
        payload += encode_long(index) + encode_long(1)
    payload += encode_long(0) + encode_long(0)
    return payload


def test_registry_enforces_max_depth():
    schema = recursive_schema()
    registry = SchemaRegistry(schema, max_depth=8)
    with pytest.raises(DecodeError):
        registry.decode(schema, nested_payload(200))


def test_resolver_enforces_max_depth():
    schema = parse_schema(recursive_schema())
    resolver = Resolver(schema, schema, max_depth=8)
    with pytest.raises(DecodeError):
        resolver.decode(nested_payload(200))


def test_shallow_recursive_payload_still_decodes_under_limit():
    schema = recursive_schema()
    registry = SchemaRegistry(schema, max_depth=16)
    value = registry.decode(schema, nested_payload(3))
    assert value["value"] == 0
    assert value["next"]["next"]["next"] == {"value": 0, "next": None}


def test_default_registry_depth_is_bounded():
    schema = recursive_schema()
    registry = SchemaRegistry(schema)
    with pytest.raises(DecodeError):
        registry.decode(schema, nested_payload(100))
