"""Regression tests for the login repair after the service split.

These encode the normative contract in ``docs/hash-format.md`` and
``docs/hash-policy.md``: historical ``pbkdf2_sha256`` parsing and
verification, pepper rotation transparency, the format/internal error
contract at the login boundary, and exactly-once parameter/pepper
write-back with stable ``needs_rehash`` results.
"""

from __future__ import annotations

import base64

import pytest

from passreforge.hashfmt import format as hashformat
from passreforge.hashfmt.pepper import Keyring, PepperError
from passreforge.login import migrate
from passreforge.login.policy import DEFAULT_POLICY, Policy
from passreforge.login.verify import Outcome, verify_password
from service.login import AccountRecord, InMemoryStore, LoginService

V1_PEPPER = b"pepper-v1-secret"
V2_PEPPER = b"pepper-v2-secret"
LEGACY_SALT = b"legacy-salt-01"


def b64(raw: bytes) -> str:
    return base64.b64encode(raw).decode("ascii")


def legacy_stored(
    password: str,
    *,
    iterations: int = 200_000,
    salt: bytes = LEGACY_SALT,
    key_id: str = "v1",
    pepper: bytes = V1_PEPPER,
) -> str:
    digest = hashformat.derive(
        hashformat.LEGACY_ALGO,
        {"iterations": iterations},
        salt,
        password,
        pepper,
    )
    return (
        f"pbkdf2_sha256${iterations}${b64(salt)}"
        f"${key_id}:{b64(digest)}"
    )


def scrypt_stored(
    password: str,
    params: dict[str, int],
    *,
    salt: bytes | None = None,
    key_id: str = "v2",
    pepper: bytes = V2_PEPPER,
) -> str:
    salt = salt if salt is not None else hashformat.new_salt()
    digest = hashformat.derive(
        hashformat.CURRENT_ALGO, params, salt, password, pepper
    )
    return (
        f"scrypt${params['ln']}:{params['r']}:{params['p']}"
        f"${b64(salt)}${b64(digest)}${key_id}"
    )


def rotated_keyring() -> Keyring:
    return Keyring.from_mapping(
        {"v1": V1_PEPPER, "v2": V2_PEPPER}, current="v2"
    )


def login_service(
    records: list[AccountRecord], keyring: Keyring | None = None
) -> tuple[LoginService, InMemoryStore]:
    store = InMemoryStore(records)
    service = LoginService(store, keyring or rotated_keyring(), DEFAULT_POLICY)
    return service, store


# ---------------------------------------------------------------------------
# Historical pbkdf2_sha256 layout
# ---------------------------------------------------------------------------


def test_parse_legacy_layout_carries_all_fields_and_key_id() -> None:
    stored = legacy_stored("Correct Horse!", key_id="v1")

    parsed = hashformat.parse_hash(stored)

    assert parsed.algo == hashformat.LEGACY_ALGO
    assert parsed.params == {"iterations": 200_000}
    assert parsed.salt == LEGACY_SALT
    assert parsed.key_id == "v1"
    assert len(parsed.digest) == hashformat.DEFAULT_DKLEN

    expected = hashformat.derive(
        parsed.algo, parsed.params, parsed.salt, "Correct Horse!", V1_PEPPER
    )
    assert hashformat.matches(parsed.digest, expected)


def test_parse_legacy_surfaces_key_id_unchanged() -> None:
    stored = legacy_stored("pw", key_id="key-2024")

    assert hashformat.parse_hash(stored).key_id == "key-2024"


@pytest.mark.parametrize(
    "bad",
    [
        "not-a-hash",
        "",
        "pbkdf2_sha256$200000$c2FsdA==$v1",
        "pbkdf2_sha256$200000$c2FsdA==$v1:ZGlnZXN0:extra",
        "pbkdf2_sha256$not-an-int$c2FsdA==$v1:ZGln",
        "pbkdf2_sha256$200000$@@@$v1:ZGln",
        "pbkdf2_sha256$200000$c2FsdA==$:ZGln",
        "pbkdf2_sha256$200000$c2FsdA==$v1:",
        "scrypt$15:8:1$c2FsdA==$ZGlnZXN0",
        "scrypt$abc:8:1$c2FsdA==$ZGlnZXN0$v1",
        "scrypt$15:8:1$@@@$ZGlnZXN0$v1",
        "scrypt$15:8:1$c2FsdA==$ZGlnZXN0$",
        "bcrypt$10$c2FsdA==$ZGlnZXN0",
    ],
)
def test_parse_rejects_malformed_values(bad: str) -> None:
    with pytest.raises(ValueError):
        hashformat.parse_hash(bad)


# ---------------------------------------------------------------------------
# Versioned keyring resolution
# ---------------------------------------------------------------------------


def test_keyring_resolves_named_ids_exactly() -> None:
    keyring = rotated_keyring()

    assert keyring.get("v1") == V1_PEPPER
    assert keyring.get("v2") == V2_PEPPER


def test_keyring_unknown_or_missing_id_fails_loudly() -> None:
    keyring = rotated_keyring()

    with pytest.raises(PepperError):
        keyring.get("v9")
    with pytest.raises(PepperError):
        keyring.get(None)


def test_rotate_keeps_old_version_available() -> None:
    keyring = Keyring.from_mapping({"v1": V1_PEPPER}, current="v1")

    keyring.rotate("v2", V2_PEPPER)

    assert keyring.current == "v2"
    assert keyring.get("v1") == V1_PEPPER
    assert keyring.get("v2") == V2_PEPPER


# ---------------------------------------------------------------------------
# Policy floor
# ---------------------------------------------------------------------------


def test_iterations_floor_applies_to_legacy_maps() -> None:
    policy = Policy()

    assert policy.minimum_ok({"iterations": 200_000})
    assert not policy.minimum_ok({"iterations": 100_000})


def test_scrypt_floor_boundary_is_numeric() -> None:
    assert DEFAULT_POLICY.minimum_ok({"ln": 14, "r": 8, "p": 1})
    assert not DEFAULT_POLICY.minimum_ok({"ln": 13, "r": 8, "p": 1})
    assert not DEFAULT_POLICY.minimum_ok({"ln": 15, "r": 7, "p": 1})


# ---------------------------------------------------------------------------
# needs_rehash decision consistency
# ---------------------------------------------------------------------------


def test_needs_rehash_false_for_current_parameters_and_key() -> None:
    parsed = hashformat.parse_hash(
        scrypt_stored("pw", {"ln": 15, "r": 8, "p": 1}, key_id="v2")
    )

    assert migrate.needs_rehash(parsed, DEFAULT_POLICY, rotated_keyring()) is False


@pytest.mark.parametrize(
    "params,expected",
    [
        ({"ln": 10, "r": 8, "p": 1}, True),
        ({"ln": 13, "r": 8, "p": 1}, True),
        ({"ln": 14, "r": 8, "p": 1}, False),
        ({"ln": 15, "r": 8, "p": 1}, False),
        ({"ln": 15, "r": 7, "p": 1}, True),
    ],
)
def test_needs_rehash_follows_numeric_floor(
    params: dict[str, int], expected: bool
) -> None:
    parsed = hashformat.parse_hash(
        scrypt_stored("pw", params, key_id="v2")
    )

    assert migrate.needs_rehash(parsed, DEFAULT_POLICY, rotated_keyring()) is expected


def test_needs_rehash_true_for_non_current_key_id() -> None:
    parsed = hashformat.parse_hash(
        scrypt_stored("pw", {"ln": 15, "r": 8, "p": 1}, key_id="v1", pepper=V1_PEPPER)
    )

    assert migrate.needs_rehash(parsed, DEFAULT_POLICY, rotated_keyring()) is True


def test_needs_rehash_true_for_legacy_layout() -> None:
    parsed = hashformat.parse_hash(legacy_stored("pw", key_id="v1"))

    assert migrate.needs_rehash(parsed, DEFAULT_POLICY, rotated_keyring()) is True


# ---------------------------------------------------------------------------
# verify_password outcomes
# ---------------------------------------------------------------------------


def test_verify_legacy_correct_password_after_pepper_rotation() -> None:
    stored = legacy_stored("Correct Horse!", key_id="v1")

    result = verify_password(
        stored, "Correct Horse!", DEFAULT_POLICY, rotated_keyring()
    )

    assert result.ok is True
    assert result.outcome is Outcome.OK
    assert result.needs_upgrade is True
    assert result.is_password_failure is False


def test_verify_legacy_wrong_password_is_mismatch() -> None:
    stored = legacy_stored("Correct Horse!", key_id="v1")

    result = verify_password(
        stored, "wrong password", DEFAULT_POLICY, rotated_keyring()
    )

    assert result.ok is False
    assert result.outcome is Outcome.MISMATCH
    assert result.is_password_failure is True
    assert result.needs_upgrade is False


def test_verify_scrypt_v1_record_after_rotation_uses_recorded_key() -> None:
    stored = scrypt_stored(
        "pw-v1", {"ln": 15, "r": 8, "p": 1}, key_id="v1", pepper=V1_PEPPER
    )

    result = verify_password(stored, "pw-v1", DEFAULT_POLICY, rotated_keyring())

    assert result.ok is True
    assert result.outcome is Outcome.OK
    assert result.needs_upgrade is True


def test_verify_current_record_reports_no_upgrade() -> None:
    stored = scrypt_stored("pw", {"ln": 15, "r": 8, "p": 1}, key_id="v2")

    result = verify_password(stored, "pw", DEFAULT_POLICY, rotated_keyring())

    assert result.ok is True
    assert result.needs_upgrade is False


def test_verify_low_parameter_record_succeeds_and_flags_upgrade() -> None:
    stored = scrypt_stored("weak", {"ln": 10, "r": 8, "p": 1}, key_id="v2")

    result = verify_password(stored, "weak", DEFAULT_POLICY, rotated_keyring())

    assert result.ok is True
    assert result.outcome is Outcome.OK
    assert result.needs_upgrade is True


@pytest.mark.parametrize(
    "bad",
    ["not-a-hash", "garbage$value", "scrypt$15:8:1$c2FsdA==$ZGlnZXN0$"],
)
def test_verify_malformed_is_format_error_not_mismatch(bad: str) -> None:
    result = verify_password(bad, "whatever", DEFAULT_POLICY, rotated_keyring())

    assert result.ok is False
    assert result.outcome is Outcome.FORMAT_ERROR
    assert result.is_password_failure is False


def test_verify_unknown_key_id_is_internal_error_not_mismatch() -> None:
    stored = scrypt_stored(
        "pw", {"ln": 15, "r": 8, "p": 1}, key_id="v9", pepper=b"some-other-pepper"
    )

    result = verify_password(stored, "pw", DEFAULT_POLICY, rotated_keyring())

    assert result.ok is False
    assert result.outcome is Outcome.INTERNAL_ERROR
    assert result.is_password_failure is False


# ---------------------------------------------------------------------------
# LoginService boundary: counters, status and write-back
# ---------------------------------------------------------------------------


def test_login_legacy_user_rewrites_once_then_settles() -> None:
    stored = legacy_stored("Correct Horse!", key_id="v1")
    service, store = login_service(
        [AccountRecord("legacy", stored, failed_attempts=3)]
    )

    first = service.login("legacy", "Correct Horse!")

    assert first.ok is True
    assert first.status == 200
    assert first.reason == "ok"
    assert first.upgraded is True
    assert store.get("legacy").failed_attempts == 0
    assert len(store.writes) == 1

    written_user, new_stored = store.writes[0]
    assert written_user == "legacy"
    fields = new_stored.split("$")
    assert len(fields) == 5
    assert fields[0] == hashformat.CURRENT_ALGO
    assert fields[1] == "15:8:1"
    assert fields[4] == "v2"

    reparsed = hashformat.parse_hash(new_stored)
    assert migrate.needs_rehash(reparsed, DEFAULT_POLICY, rotated_keyring()) is False
    rewritten_check = verify_password(
        new_stored, "Correct Horse!", DEFAULT_POLICY, rotated_keyring()
    )
    assert rewritten_check.ok is True
    assert rewritten_check.needs_upgrade is False

    second = service.login("legacy", "Correct Horse!")

    assert second.ok is True
    assert second.status == 200
    assert second.upgraded is False
    assert len(store.writes) == 1
    assert store.get("legacy").failed_attempts == 0
    assert store.get("legacy").stored_hash == new_stored


def test_login_pre_rotation_scrypt_user_rewrites_to_current_key() -> None:
    old = scrypt_stored(
        "pw-v1", {"ln": 15, "r": 8, "p": 1}, key_id="v1", pepper=V1_PEPPER
    )
    service, store = login_service([AccountRecord("rotated", old)])

    response = service.login("rotated", "pw-v1")

    assert response.status == 200
    assert response.upgraded is True
    assert len(store.writes) == 1
    assert store.writes[0][1].split("$")[4] == "v2"

    again = service.login("rotated", "pw-v1")

    assert again.status == 200
    assert again.upgraded is False
    assert len(store.writes) == 1


def test_login_low_parameter_record_rewrites_to_target_params() -> None:
    weak = scrypt_stored("weak-pw", {"ln": 10, "r": 8, "p": 1}, key_id="v2")
    service, store = login_service([AccountRecord("weak", weak)])

    response = service.login("weak", "weak-pw")

    assert response.status == 200
    assert response.upgraded is True
    assert len(store.writes) == 1
    new_stored = store.writes[0][1]
    assert new_stored.split("$")[1] == "15:8:1"
    assert hashformat.parse_hash(new_stored).params == {
        "ln": 15,
        "r": 8,
        "p": 1,
    }

    assert service.login("weak", "weak-pw").status == 200
    assert len(store.writes) == 1


def test_login_current_record_performs_no_write() -> None:
    current = scrypt_stored("s3cret", {"ln": 15, "r": 8, "p": 1}, key_id="v2")
    service, store = login_service([AccountRecord("fresh", current)])

    response = service.login("fresh", "s3cret")

    assert response.status == 200
    assert response.upgraded is False
    assert store.writes == []
    assert store.get("fresh").failed_attempts == 0


@pytest.mark.parametrize(
    "damaged",
    [
        "not-a-hash",
        "scrypt$15:8:1$c2FsdA==$ZGlnZXN0$v9",
    ],
)
def test_login_damaged_record_is_5xx_and_never_counts_failure(
    damaged: str,
) -> None:
    service, store = login_service(
        [AccountRecord("damaged", damaged, failed_attempts=2)]
    )

    first = service.login("damaged", "any-password")

    assert first.ok is False
    assert 500 <= first.status < 600
    assert first.reason != "invalid_credentials"
    assert store.get("damaged").failed_attempts == 2
    assert store.writes == []

    second = service.login("damaged", "any-password")

    assert second.ok is False
    assert 500 <= second.status < 600
    assert store.get("damaged").failed_attempts == 2
    assert store.writes == []


def test_login_wrong_password_on_legacy_record_still_counts() -> None:
    stored = legacy_stored("Correct Horse!", key_id="v1")
    service, store = login_service([AccountRecord("legacy", stored)])

    response = service.login("legacy", "wrong password")

    assert response.ok is False
    assert response.status == 401
    assert response.reason == "invalid_credentials"
    assert store.get("legacy").failed_attempts == 1
    assert store.writes == []


def test_login_wrong_password_on_current_record_increments_counter() -> None:
    stored = scrypt_stored("s3cret", {"ln": 15, "r": 8, "p": 1}, key_id="v2")
    keyring = Keyring.from_mapping({"v2": V2_PEPPER}, current="v2")
    service, store = login_service(
        [AccountRecord("alice", stored, failed_attempts=1)], keyring
    )

    response = service.login("alice", "wrong")

    assert response.ok is False
    assert response.status == 401
    assert response.reason == "invalid_credentials"
    assert store.get("alice").failed_attempts == 2
    assert store.writes == []
