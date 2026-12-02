"""Contract tests for the behaviours fixed against docs/ sections
2.4, 3.1, 5.2, 6 and 9.2. Each test names the payload shape that
exposed the defect during reconciliation intake."""

import pytest

from jsonsieve import (
    DuplicateKeyError,
    Intake,
    LimitExceeded,
    NumberOutOfRange,
    PrototypeKeyError,
    SchemaError,
    TenantSchema,
)


def make_intake(*whitelist, required=()):
    schema = TenantSchema(
        tenant="acme", whitelist=list(whitelist), required=list(required)
    )
    return Intake(schema=schema)


# -- docs/intake-schema.md section 3.1: path whitelist ---------------------


def test_nested_key_outside_whitelist_is_rejected():
    intake = make_intake("id", "user.role")
    with pytest.raises(SchemaError) as exc:
        intake.submit(b'{"id": 1, "user": {"role": "admin", "email": "a@b"}}')
    assert exc.value.code == "schema_error"
    assert exc.value.path == "/user/email"
    assert len(intake.store) == 0


def test_whitelisted_nested_path_is_accepted():
    intake = make_intake("id", "user.role")
    result = intake.submit(b'{"id": 1, "user": {"role": "admin"}}')
    assert result.document == {"id": 1, "user": {"role": "admin"}}


def test_terminal_entry_with_no_deeper_entries_accepts_no_keys():
    intake = make_intake("user")
    with pytest.raises(SchemaError):
        intake.submit(b'{"user": {"role": "admin"}}')


def test_whitelist_does_not_apply_to_array_elements():
    intake = make_intake("users")
    result = intake.submit(b'{"users": [{"anything": 1}]}')
    assert result.document == {"users": [{"anything": 1}]}


def test_nested_required_key_must_be_present():
    intake = make_intake("id", "user.role", required=("user.role",))
    with pytest.raises(SchemaError) as exc:
        intake.submit(b'{"id": 1, "user": {}}')
    assert exc.value.path == "/user/role"


# -- docs/intake-schema.md section 5.2: duplicate keys ---------------------


def test_strict_mode_rejects_duplicate_keys():
    intake = make_intake("id")
    with pytest.raises(DuplicateKeyError) as exc:
        intake.submit(b'{"id": 1, "id": 2}')
    assert exc.value.code == "duplicate_key"
    assert len(intake.store) == 0


def test_strict_mode_detects_canonical_duplicates():
    intake = make_intake("id")
    with pytest.raises(DuplicateKeyError):
        intake.submit('{"id": 1, "ｉｄ": 2}'.encode("utf-8"))


def test_strict_duplicate_detected_at_any_depth():
    intake = make_intake("user.role")
    with pytest.raises(DuplicateKeyError):
        intake.submit(b'{"user": {"role": "a", "role": "b"}}')


def test_lenient_mode_last_duplicate_wins_at_first_position():
    intake = Intake()
    result = intake.submit(b'{"a": 1, "b": 2, "a": 3}')
    assert result.document == {"a": 3, "b": 2}


# -- docs/intake-schema.md section 2.4: numeric acceptance -----------------


def test_overflow_float_is_rejected_not_stored_as_null():
    intake = Intake()
    with pytest.raises(NumberOutOfRange) as exc:
        intake.submit(b'{"v": 1e400}')
    assert exc.value.code == "number_out_of_range"
    assert exc.value.path == "/v"
    assert len(intake.store) == 0


def test_underflow_float_is_accepted_as_zero():
    intake = Intake()
    result = intake.submit(b'{"v": 1e-400}')
    assert result.document == {"v": 0.0}


def test_integer_beyond_safe_range_is_rejected():
    intake = Intake()
    with pytest.raises(NumberOutOfRange):
        intake.submit(b'{"id": 9007199254740993}')


def test_integer_range_applies_inside_arrays():
    intake = Intake()
    with pytest.raises(NumberOutOfRange):
        intake.submit(b'{"ids": [9007199254740993]}')


def test_integer_at_safe_boundary_is_accepted():
    intake = Intake()
    result = intake.submit(b'{"id": 9007199254740991}')
    assert result.document == {"id": 9007199254740991}


def test_negative_zero_float_canonicalises_to_positive_zero():
    intake = Intake()
    negative = intake.submit(b'{"z": -0.0}')
    positive = intake.submit(b'{"z": 0.0}')
    assert negative.record.identity == positive.record.identity
    assert len(intake.store) == 1


def test_integral_float_keeps_its_type_and_replay_is_idempotent():
    intake = Intake()
    result = intake.submit(b'{"n": 2.0}')
    assert result.document == {"n": 2.0}
    assert isinstance(result.document["n"], float)
    again = intake.store.put(result.record.tenant, result.record.document)
    assert again is result.record
    assert len(intake.store) == 1


# -- docs/normalize.md section 9.2: reserved keys --------------------------


def test_reserved_key_is_rejected_in_lenient_mode():
    intake = Intake()
    with pytest.raises(PrototypeKeyError) as exc:
        intake.submit(b'{"__proto__": {"polluted": true}}')
    assert exc.value.code == "prototype_key"
    assert len(intake.store) == 0


def test_reserved_key_is_rejected_at_any_depth():
    intake = Intake()
    with pytest.raises(PrototypeKeyError):
        intake.submit(b'{"a": [{"b": {"constructor": 1}}]}')


def test_reserved_key_introduced_through_escape_is_rejected():
    intake = Intake()
    with pytest.raises(PrototypeKeyError):
        intake.submit(b'{"\\u005f\\u005fproto\\u005f\\u005f": 1}')


# -- docs/normalize.md section 6: structural limits ------------------------


def test_array_element_limit_is_enforced():
    intake = Intake()
    payload = b'{"tags": [' + b",".join([b"1"] * 100_001) + b"]}"
    with pytest.raises(LimitExceeded) as exc:
        intake.submit(payload)
    assert exc.value.code == "limit_exceeded"


def test_array_at_element_limit_is_accepted():
    intake = Intake()
    payload = b'{"tags": [' + b",".join([b"1"] * 100_000) + b"]}"
    assert len(intake.submit(payload).document["tags"]) == 100_000


def test_deep_nesting_fails_with_limit_error_not_recursion():
    intake = Intake()
    payload = b'{"a": ' + b"[" * 1500 + b"1" + b"]" * 1500 + b"}"
    with pytest.raises(LimitExceeded):
        intake.submit(payload)
