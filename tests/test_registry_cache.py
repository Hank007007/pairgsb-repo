from avrores import SchemaRegistry, encode_long, encode_string, resolver_key


def reading(namespace, extra=False):
    fields = [{"name": "value", "type": "int"}]
    if extra:
        fields.append({"name": "extra", "type": "string"})
    return {
        "type": "record",
        "name": "Reading",
        "namespace": namespace,
        "fields": fields,
    }


def reader_schema():
    return {
        "type": "record",
        "name": "Reading",
        "namespace": "a",
        "aliases": ["b.Reading"],
        "fields": [{"name": "value", "type": "int"}],
    }


def test_resolvers_are_distinct_across_namespaces():
    registry = SchemaRegistry(reader_schema())
    first = registry.resolver_for(reading("a", extra=True))
    second = registry.resolver_for(reading("b"))
    assert first is not second
    keys = registry.cached_resolver_keys()
    assert len(keys) == 2
    fullnames = {key[0] for key in keys}
    assert fullnames == {"a.Reading", "b.Reading"}


def test_each_producer_uses_its_own_compiled_resolver():
    registry = SchemaRegistry(reader_schema())
    registry.resolver_for(reading("a", extra=True))
    registry.resolver_for(reading("b"))
    assert registry.decode(
        reading("a", extra=True), encode_long(9) + encode_string("probe")
    ) == {"value": 9}
    assert registry.decode(reading("b"), encode_long(8)) == {"value": 8}


def test_same_fullname_with_changed_fields_gets_own_entry():
    registry = SchemaRegistry(
        {
            "type": "record",
            "name": "Reading",
            "namespace": "a",
            "fields": [{"name": "value", "type": "int"}],
        }
    )
    v1 = reading("a")
    v2 = reading("a", extra=True)
    first = registry.resolver_for(v1)
    second = registry.resolver_for(v2)
    assert first is not second
    assert len(registry.cached_resolver_keys()) == 2


def test_identical_documents_share_one_resolver():
    registry = SchemaRegistry(reader_schema())
    first = registry.resolver_for(reading("b"))
    second = registry.resolver_for(reading("b"))
    assert first is second
    assert len(registry.cached_resolver_keys()) == 1


def test_resolver_key_combines_fullname_and_fingerprint():
    parsed_schema = reading("a")
    from avrores.schema import parse_schema
    from avrores.registry import schema_fingerprint

    parsed = parse_schema(parsed_schema)
    key = resolver_key(parsed, schema_fingerprint(parsed_schema))
    assert key[0] == "a.Reading"
    assert "Reading" in key[1]
