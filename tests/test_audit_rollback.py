"""Audit log and rollback behaviour for a single untouched round."""

from rotorch import AuditLog, Executor, rollback
from rotorch.planner import Step


def test_audit_is_append_only(database, clock):
    audit = AuditLog(clock=clock)
    executor = Executor([database], audit, clock=clock)
    executor.run_step(Step("rotate-db", "database"), "round-50")

    before = len(audit)
    audit.record("round-50", "rotate-db", "database", "note")

    assert len(audit) == before + 1
    assert audit.entries(rotation_id="round-50")[-1].action == "note"


def test_audit_records_the_backend_and_step(database, clock):
    audit = AuditLog(clock=clock)
    executor = Executor([database], audit, clock=clock)
    executor.run_step(Step("rotate-db", "database"), "round-51")

    (apply_entry,) = audit.entries(rotation_id="round-51", action="apply")
    assert apply_entry.backend == "database"
    assert apply_entry.step_id == "rotate-db"
    assert apply_entry.current_version == 2
    assert apply_entry.to_dict()["backend"] == "database"


def test_rollback_returns_a_record_per_touched_backend(database, clock):
    audit = AuditLog(clock=clock)
    executor = Executor([database], audit, clock=clock)
    executor.run_step(Step("rotate-db", "database"), "round-52")

    records = rollback(audit, {"database": database}, "round-52")

    assert len(records) == 1
    assert records[0].backend == "database"
    assert any(
        entry.action == "rollback"
        for entry in audit.entries(rotation_id="round-52")
    )
