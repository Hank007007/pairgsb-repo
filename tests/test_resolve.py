import pytest

from avrores import ResolutionError, Resolver, decode_record, parse_schema
from avrores.decode import encode_long, encode_string


def resolve(writer, reader, data):
    resolver = Resolver(parse_schema(writer), parse_schema(reader))
    return decode_record(resolver, data)


def test_added_field_uses_default():
    writer = {
        "type": "record",
        "name": "Reading",
        "fields": [{"name": "value", "type": "int"}],
    }
    reader = {
        "type": "record",
        "name": "Reading",
        "fields": [
            {"name": "value", "type": "int"},
            {"name": "unit", "type": "string", "default": "C"},
        ],
    }
    assert resolve(writer, reader, encode_long(21)) == {"value": 21, "unit": "C"}


def test_removed_field_is_skipped():
    writer = {
        "type": "record",
        "name": "Reading",
        "fields": [
            {"name": "value", "type": "int"},
            {"name": "sensor", "type": "string"},
        ],
    }
    reader = {
        "type": "record",
        "name": "Reading",
        "fields": [{"name": "value", "type": "int"}],
    }
    payload = encode_long(7) + encode_string("thermo")
    assert resolve(writer, reader, payload) == {"value": 7}


def test_field_order_differs_between_writer_and_reader():
    writer = {
        "type": "record",
        "name": "Pair",
        "fields": [
            {"name": "left", "type": "int"},
            {"name": "right", "type": "int"},
        ],
    }
    reader = {
        "type": "record",
        "name": "Pair",
        "fields": [
            {"name": "right", "type": "int"},
            {"name": "left", "type": "int"},
        ],
    }
    payload = encode_long(1) + encode_long(2)
    assert resolve(writer, reader, payload) == {"left": 1, "right": 2}


def test_int_promoted_to_double():
    writer = {
        "type": "record",
        "name": "M",
        "fields": [{"name": "n", "type": "int"}],
    }
    reader = {
        "type": "record",
        "name": "M",
        "fields": [{"name": "n", "type": "double"}],
    }
    assert resolve(writer, reader, encode_long(12)) == {"n": 12}


def test_reader_union_picks_matching_branch():
    writer = {
        "type": "record",
        "name": "Event",
        "fields": [{"name": "payload", "type": "int"}],
    }
    reader = {
        "type": "record",
        "name": "Event",
        "fields": [{"name": "payload", "type": ["int", "string"]}],
    }
    assert resolve(writer, reader, encode_long(5)) == {"payload": 5}


def test_writer_union_branch_resolved_by_identity():
    writer = {
        "type": "record",
        "name": "Event",
        "fields": [{"name": "payload", "type": ["null", "string"]}],
    }
    reader = {
        "type": "record",
        "name": "Event",
        "fields": [{"name": "payload", "type": ["null", "string"]}],
    }
    payload = encode_long(1) + encode_string("hello")
    assert resolve(writer, reader, payload) == {"payload": "hello"}


def test_field_alias_supplies_renamed_field():
    writer = {
        "type": "record",
        "name": "User",
        "fields": [{"name": "id", "type": "int"}],
    }
    reader = {
        "type": "record",
        "name": "User",
        "fields": [
            {"name": "identifier", "type": "int", "aliases": ["id"]},
        ],
    }
    assert resolve(writer, reader, encode_long(33)) == {"identifier": 33}


def test_enum_symbol_maps_to_reader_default():
    writer = {
        "type": "record",
        "name": "Msg",
        "fields": [
            {
                "name": "colour",
                "type": {
                    "type": "enum",
                    "name": "Colour",
                    "symbols": ["RED", "GREEN", "BLUE"],
                },
            }
        ],
    }
    reader = {
        "type": "record",
        "name": "Msg",
        "fields": [
            {
                "name": "colour",
                "type": {
                    "type": "enum",
                    "name": "Colour",
                    "symbols": ["RED", "GREEN", "UNKNOWN"],
                    "default": "UNKNOWN",
                },
            }
        ],
    }
    assert resolve(writer, reader, encode_long(1)) == {"colour": "GREEN"}
    assert resolve(writer, reader, encode_long(2)) == {"colour": "UNKNOWN"}


def test_enum_symbol_without_reader_default_fails():
    writer = {
        "type": "record",
        "name": "Msg",
        "fields": [
            {
                "name": "colour",
                "type": {
                    "type": "enum",
                    "name": "Colour",
                    "symbols": ["RED", "BLUE"],
                },
            }
        ],
    }
    reader = {
        "type": "record",
        "name": "Msg",
        "fields": [
            {
                "name": "colour",
                "type": {
                    "type": "enum",
                    "name": "Colour",
                    "symbols": ["RED"],
                },
            }
        ],
    }
    with pytest.raises(ResolutionError):
        Resolver(parse_schema(writer), parse_schema(reader))


def test_reader_field_without_default_fails():
    writer = {
        "type": "record",
        "name": "R",
        "fields": [{"name": "a", "type": "int"}],
    }
    reader = {
        "type": "record",
        "name": "R",
        "fields": [
            {"name": "a", "type": "int"},
            {"name": "b", "type": "int"},
        ],
    }
    with pytest.raises(ResolutionError):
        Resolver(parse_schema(writer), parse_schema(reader))


def test_array_promotion_of_items():
    writer = {
        "type": "record",
        "name": "R",
        "fields": [
            {"name": "xs", "type": {"type": "array", "items": "int"}},
        ],
    }
    reader = {
        "type": "record",
        "name": "R",
        "fields": [
            {"name": "xs", "type": {"type": "array", "items": "long"}},
        ],
    }
    payload = encode_long(2) + encode_long(1) + encode_long(2) + b"\x00"
    assert resolve(writer, reader, payload) == {"xs": [1, 2]}


def test_named_record_inside_field_resolves():
    writer = {
        "type": "record",
        "name": "Outer",
        "fields": [
            {
                "name": "inner",
                "type": {
                    "type": "record",
                    "name": "Inner",
                    "fields": [{"name": "v", "type": "int"}],
                },
            }
        ],
    }
    reader = {
        "type": "record",
        "name": "Outer",
        "fields": [
            {
                "name": "inner",
                "type": {
                    "type": "record",
                    "name": "Inner",
                    "fields": [
                        {"name": "v", "type": "long"},
                        {"name": "tag", "type": "string", "default": "x"},
                    ],
                },
            }
        ],
    }
    assert resolve(writer, reader, encode_long(4)) == {
        "inner": {"v": 4, "tag": "x"}
    }
