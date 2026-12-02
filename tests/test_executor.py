"""Executor behaviour for a single step with no failures."""

from datetime import timedelta

from rotorch import AuditLog, Executor, RotationFailed
from rotorch.planner import Step


def test_run_step_applies_a_new_credential(database, clock):
    audit = AuditLog(clock=clock)
    executor = Executor([database], audit, clock=clock)

    step = Step("rotate-db", "database")
    result = executor.run_step(step, "round-42")

    assert result.current.version == 2
    assert database.current_version == 2
    assert any(
        entry.action == "apply" and entry.step_id == "rotate-db"
        for entry in audit.entries(rotation_id="round-42")
    )


def test_run_executes_the_planned_steps(database, clock):
    audit = AuditLog(clock=clock)
    executor = Executor([database], audit, clock=clock)
    steps = [Step("rotate-db", "database")]

    result = executor.run(steps, "round-43")

    assert result.order == ["rotate-db"]
    assert result.to_dict() == {"rotation_id": "round-43", "order": ["rotate-db"]}


def test_generated_value_reaches_the_backend(database, clock):
    executor = Executor([database], AuditLog(clock=clock), clock=clock)
    step = Step("rotate-db", "database")

    executor.run_step(step, "round-44")

    current = database.current()
    assert current.value.startswith("db-rotate-db-")
    assert database.verify(current.value) is True


def test_unregistered_backend_is_reported(database, clock):
    executor = Executor([database], AuditLog(clock=clock), clock=clock)
    step = Step("rotate-unknown", "nosuch")

    try:
        executor.run([step], "round-45")
    except RotationFailed as exc:
        assert exc.failed_step.backend == "nosuch"
    else:  # pragma: no cover
        raise AssertionError("expected the executor to reject the step")
