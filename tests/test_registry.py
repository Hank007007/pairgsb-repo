import pytest

from avrores import SchemaRegistry, parse_schema
from avrores.decode import encode_long


def writer_schema(**overrides):
    schema = {
        "type": "record",
        "name": "Reading",
        "fields": [{"name": "value", "type": "int"}],
    }
    schema.update(overrides)
    return schema


def reader_schema():
    return {
        "type": "record",
        "name": "Reading",
        "fields": [
            {"name": "value", "type": "int"},
            {"name": "unit", "type": "string", "default": "C"},
        ],
    }


def test_registry_decodes_with_cached_resolver():
    registry = SchemaRegistry(reader_schema())
    payload = encode_long(17)
    assert registry.decode(writer_schema(), payload) == {"value": 17, "unit": "C"}


def test_registry_reuses_resolver_for_same_schema():
    registry = SchemaRegistry(reader_schema())
    first = registry.resolver_for(writer_schema())
    second = registry.resolver_for(writer_schema())
    assert first is second
    assert len(registry.cached_resolver_keys()) == 1


def test_registry_accepts_json_text():
    import json

    registry = SchemaRegistry(json.dumps(reader_schema()))
    resolver = registry.resolver_for(json.dumps(writer_schema()))
    assert resolver.decode(encode_long(3)) == {"value": 3, "unit": "C"}


def test_registry_rejects_unresolvable_pair():
    from avrores import ResolutionError

    registry = SchemaRegistry(
        {
            "type": "record",
            "name": "Reading",
            "fields": [{"name": "value", "type": "string"}],
        }
    )
    writer = {
        "type": "record",
        "name": "Reading",
        "fields": [{"name": "value", "type": "boolean"}],
    }
    with pytest.raises(ResolutionError):
        registry.resolver_for(writer)


def test_registry_reports_decoding_errors():
    from avrores import DecodeError

    registry = SchemaRegistry(reader_schema())
    with pytest.raises(DecodeError):
        registry.decode(writer_schema(), b"\x80\x80")


def test_schema_fingerprint_is_order_insensitive():
    from avrores import schema_fingerprint

    left = {"type": "record", "name": "R", "fields": []}
    right = {"name": "R", "type": "record", "fields": []}
    assert schema_fingerprint(left) == schema_fingerprint(right)


def test_parse_schema_exposes_fullname():
    schema = parse_schema(
        {"type": "record", "name": "User", "namespace": "a", "fields": []}
    )
    assert schema.fullname == "a.User"
    assert schema.name == "User"
    assert schema.namespace == "a"
