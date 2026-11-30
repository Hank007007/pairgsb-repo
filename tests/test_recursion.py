from avrores import Resolver, parse_schema
from avrores.decode import encode_long


def test_recursive_linked_list_within_limit():
    schema = {
        "type": "record",
        "name": "Node",
        "fields": [
            {"name": "value", "type": "int"},
            {"name": "next", "type": ["null", "Node"]},
        ],
    }
    parsed = parse_schema(schema)
    payload = (
        encode_long(1)
        + encode_long(1)
        + encode_long(2)
        + encode_long(1)
        + encode_long(3)
        + encode_long(0)
    )
    reader = parse_schema(schema)
    resolver = Resolver(parsed, reader)
    assert resolver.decode(payload) == {
        "value": 1,
        "next": {"value": 2, "next": {"value": 3, "next": None}},
    }


def test_recursive_record_matches_by_fullname():
    schema = {
        "type": "record",
        "name": "Tree",
        "namespace": "x",
        "fields": [{"name": "children", "type": {"type": "array", "items": "Tree"}}],
    }
    parsed = parse_schema(schema)
    assert parsed.fields[0].schema.items is parsed
