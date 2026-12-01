import pytest

from avrores import (
    ResolutionError,
    Resolver,
    SchemaError,
    decode_record,
    encode_long,
    parse_schema,
)


def test_default_does_not_replace_a_written_value_that_fails_resolution():
    writer = {
        "type": "record",
        "name": "R",
        "fields": [{"name": "f", "type": "int"}],
    }
    reader = {
        "type": "record",
        "name": "R",
        "fields": [{"name": "f", "type": "string", "default": "unknown"}],
    }
    with pytest.raises(ResolutionError):
        Resolver(parse_schema(writer), parse_schema(reader))


def test_default_still_fills_field_absent_from_writer():
    writer = {
        "type": "record",
        "name": "R",
        "fields": [{"name": "present", "type": "int"}],
    }
    reader = {
        "type": "record",
        "name": "R",
        "fields": [
            {"name": "present", "type": "int"},
            {"name": "added", "type": "string", "default": "unknown"},
        ],
    }
    resolver = Resolver(parse_schema(writer), parse_schema(reader))
    assert decode_record(resolver, encode_long(42)) == {
        "present": 42,
        "added": "unknown",
    }


def test_union_default_must_match_first_branch():
    schema = {
        "type": "record",
        "name": "R",
        "fields": [
            {"name": "f", "type": ["null", "string"], "default": "x"}
        ],
    }
    with pytest.raises(SchemaError):
        parse_schema(schema)


def test_union_default_on_first_branch_is_accepted():
    schema = {
        "type": "record",
        "name": "R",
        "fields": [
            {"name": "f", "type": ["string", "null"], "default": "x"}
        ],
    }
    parsed = parse_schema(schema)
    assert parsed.fields[0].default == "x"


def test_default_wrong_primitive_type_is_rejected():
    schema = {
        "type": "record",
        "name": "R",
        "fields": [{"name": "f", "type": "int", "default": "oops"}],
    }
    with pytest.raises(SchemaError):
        parse_schema(schema)


def test_boolean_is_not_a_valid_numeric_default():
    schema = {
        "type": "record",
        "name": "R",
        "fields": [{"name": "f", "type": "long", "default": True}],
    }
    with pytest.raises(SchemaError):
        parse_schema(schema)


def test_enum_default_must_be_a_symbol():
    schema = {
        "type": "record",
        "name": "R",
        "fields": [
            {
                "name": "f",
                "type": {"type": "enum", "name": "E", "symbols": ["A", "B"]},
                "default": "C",
            }
        ],
    }
    with pytest.raises(SchemaError):
        parse_schema(schema)


def test_nested_collection_defaults_are_validated():
    schema = {
        "type": "record",
        "name": "R",
        "fields": [
            {
                "name": "f",
                "type": {"type": "array", "items": "int"},
                "default": [1, "two"],
            }
        ],
    }
    with pytest.raises(SchemaError):
        parse_schema(schema)


def test_record_default_must_cover_required_fields():
    schema = {
        "type": "record",
        "name": "R",
        "fields": [
            {
                "name": "f",
                "type": {
                    "type": "record",
                    "name": "I",
                    "fields": [{"name": "x", "type": "int"}],
                },
                "default": {},
            }
        ],
    }
    with pytest.raises(SchemaError):
        parse_schema(schema)
