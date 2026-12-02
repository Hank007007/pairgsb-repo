import pytest

from jsonsieve import SchemaError, TenantSchema, parse_json, validate


def make_schema(*paths, required=()):
    return TenantSchema(tenant="acme", whitelist=list(paths), required=list(required))


def test_top_level_keys_within_whitelist_pass():
    schema = make_schema("id", "name")
    validate(parse_json(b'{"id": 1, "name": "ada"}'), schema)


def test_unlisted_top_level_key_is_rejected():
    schema = make_schema("id")
    with pytest.raises(SchemaError):
        validate(parse_json(b'{"id": 1, "email": "a@b"}'), schema)


def test_required_key_must_be_present():
    schema = make_schema("id", "name", required=("name",))
    with pytest.raises(SchemaError):
        validate(parse_json(b'{"id": 1}'), schema)


def test_nested_document_under_listed_key_passes():
    schema = make_schema("user.role")
    validate(parse_json(b'{"user": {"role": "admin"}}'), schema)


def test_wildcard_segment_accepts_any_single_key():
    schema = make_schema("metrics.*")
    validate(parse_json(b'{"metrics": {"latency": 12}}'), schema)


def test_schema_loads_from_mapping():
    schema = TenantSchema.from_mapping(
        {"tenant": "acme", "whitelist": ["id", "user.role"], "required": ["id"]}
    )
    assert schema.tenant == "acme"
    assert schema.root_keys() == {"id", "user"}


def test_schema_rejects_malformed_mapping():
    with pytest.raises(ValueError):
        TenantSchema.from_mapping({"whitelist": ["id"]})
