import pytest

from avrores import (
    ResolutionError,
    Resolver,
    decode,
    encode_long,
    encode_string,
    parse_schema,
)


def user_record(namespace):
    return {
        "type": "record",
        "name": "User",
        "namespace": namespace,
        "fields": [{"name": "id", "type": "int"}],
    }


def test_same_short_name_different_namespace_does_not_resolve():
    with pytest.raises(ResolutionError):
        Resolver(parse_schema(user_record("a")), parse_schema(user_record("b")))


def test_writer_union_rejects_same_named_branch_in_other_namespace():
    writer = {
        "type": "record",
        "name": "Holder",
        "fields": [{"name": "u", "type": ["null", user_record("a")]}],
    }
    reader = {
        "type": "record",
        "name": "Holder",
        "fields": [{"name": "u", "type": ["null", user_record("b")]}],
    }
    resolver = Resolver(parse_schema(writer), parse_schema(reader))
    with pytest.raises(ResolutionError):
        resolver.decode(encode_long(1) + encode_long(7))


def test_writer_union_branch_selected_by_fullname_at_decode():
    writer = {
        "type": "record",
        "name": "Holder",
        "fields": [{"name": "u", "type": ["null", user_record("a")]}],
    }
    reader = {
        "type": "record",
        "name": "Holder",
        "fields": [{"name": "u", "type": user_record("b")}],
    }
    resolver = Resolver(parse_schema(writer), parse_schema(reader))
    with pytest.raises(ResolutionError):
        resolver.decode(encode_long(1) + encode_long(7))


def test_dotted_name_ignores_enclosing_namespace():
    nested = parse_schema(
        {
            "type": "record",
            "name": "Outer",
            "namespace": "billing",
            "fields": [
                {
                    "name": "user",
                    "type": {
                        "type": "record",
                        "name": "com.acme.User",
                        "fields": [],
                    },
                }
            ],
        }
    )
    inner = nested.fields[0].schema
    assert inner.fullname == "com.acme.User"
    assert inner.namespace == "com.acme"


def test_dotted_name_with_explicit_namespace_is_fullname():
    schema = parse_schema(
        {
            "type": "record",
            "name": "a.User",
            "namespace": "b",
            "fields": [],
        }
    )
    assert schema.fullname == "a.User"


def test_same_fullname_resolves_across_separate_documents():
    resolver = Resolver(parse_schema(user_record("a")), parse_schema(user_record("a")))
    assert resolver.decode(encode_long(11)) == {"id": 11}


def test_reader_alias_on_fullname_accepts_writer():
    writer = user_record("a")
    reader = dict(user_record("b"), aliases=["a.User"])
    resolver = Resolver(parse_schema(writer), parse_schema(reader))
    assert resolver.decode(encode_long(5)) == {"id": 5}


def test_short_name_alone_is_not_an_alias_match():
    writer = user_record("a")
    reader = dict(user_record("b"), aliases=["User"])
    with pytest.raises(ResolutionError):
        Resolver(parse_schema(writer), parse_schema(reader))


def test_enum_identity_uses_fullname():
    def colour(namespace):
        return {
            "type": "record",
            "name": "Msg",
            "fields": [
                {
                    "name": "colour",
                    "type": {
                        "type": "enum",
                        "name": "Colour",
                        "namespace": namespace,
                        "symbols": ["RED", "GREEN"],
                    },
                }
            ],
        }

    with pytest.raises(ResolutionError):
        Resolver(parse_schema(colour("a")), parse_schema(colour("b")))


def test_fixed_identity_uses_fullname_even_when_sizes_match():
    def fixed(namespace):
        return {
            "type": "record",
            "name": "Box",
            "fields": [
                {
                    "name": "tag",
                    "type": {
                        "type": "fixed",
                        "name": "Tag",
                        "namespace": namespace,
                        "size": 4,
                    },
                }
            ],
        }

    with pytest.raises(ResolutionError):
        Resolver(parse_schema(fixed("a")), parse_schema(fixed("b")))


def test_raw_union_matching_named_branch_does_not_cross_namespaces():
    schema = parse_schema(["null", user_record("a"), user_record("b")])
    payload = encode_long(2) + encode_long(3)
    value = decode(schema, payload)
    assert value.branch.fullname == "b.User"
    assert value.value == {"id": 3}
