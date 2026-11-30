from sigilpin.audit import Record
from sigilpin.counter import check_and_update
from sigilpin.policy import flags_consistent
from sigilpin.registry import CredentialRegistry
from sigilpin.scoping import rp_id_matches


def test_rp_id_matches_exact_domain():
    assert rp_id_matches("example.com", "example.com") is True


def test_register_then_get_returns_record():
    registry = CredentialRegistry()
    registry.register(
        {
            "rp_id": "example.com",
            "credential_id": "cred-1",
            "user_handle": "user-1",
            "public_key": "pk-1",
            "sign_count": 0,
        }
    )
    stored = registry.get("example.com", "cred-1")
    assert stored is not None
    assert stored["credential_id"] == "cred-1"
    assert stored["user_handle"] == "user-1"
    assert stored["sign_count"] == 0


def test_flags_consistent_for_matching_flags():
    assert flags_consistent({"backup_eligible": True, "backup_state": True}) is True


def test_audit_record_renders_base_fields():
    record = Record(
        action="register",
        rp_id="example.com",
        credential_id="cred-1",
        reason="ok",
    )
    rendered = record.as_dict()
    assert rendered == {
        "action": "register",
        "rp_id": "example.com",
        "credential_id": "cred-1",
        "reason": "ok",
    }


def test_check_and_update_advances_counter():
    outcome = check_and_update(4, 3)
    assert outcome.ok is True
    assert outcome.counter == 4
