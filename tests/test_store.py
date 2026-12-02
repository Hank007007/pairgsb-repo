from jsonsieve import Intake, Store, TenantSchema, canonical_json, parse_json


def test_store_assigns_increasing_sequence_numbers():
    store = Store()
    first = store.put("acme", {"id": 1})
    second = store.put("acme", {"id": 2})
    assert second.sequence > first.sequence
    assert len(store) == 2


def test_replaying_same_document_returns_existing_record():
    store = Store()
    first = store.put("acme", {"id": 1, "name": "ada"})
    again = store.put("acme", {"id": 1, "name": "ada"})
    assert again is first
    assert len(store) == 1


def test_same_document_under_different_tenants_is_distinct():
    store = Store()
    acme = store.put("acme", {"id": 1})
    other = store.put("other", {"id": 1})
    assert acme.identity != other.identity


def test_canonical_json_is_compact_and_preserves_order():
    document = {"z": 1, "a": [1, 2, {"k": None}]}
    assert canonical_json(document) == '{"z":1,"a":[1,2,{"k":null}]}'


def test_intake_end_to_end_with_schema():
    schema = TenantSchema.from_mapping(
        {"tenant": "acme", "whitelist": ["id", "name"], "required": ["id"]}
    )
    intake = Intake(schema=schema)
    result = intake.submit(b'{"id": 7, "name": "ada"}')
    assert result.tenant == "acme"
    assert result.document == {"id": 7, "name": "ada"}
    assert result.record.identity
    assert len(intake.store) == 1


def test_intake_lenient_mode_accepts_arbitrary_keys():
    intake = Intake()
    result = intake.submit(b'{"anything": {"goes": [1, 2, 3]}}')
    assert result.document == {"anything": {"goes": [1, 2, 3]}}
    assert result.strict is False
