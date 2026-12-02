"""Backend adapter behaviour for a single write."""

from datetime import timedelta

from rotorch.backends import ConflictError, TransientError
from rotorch.planner import Step


def test_apply_creates_a_new_version_and_keeps_the_old_one(database, clock):
    step = Step("rotate-db", "database")
    old = database.current()

    result = database.apply(step, "round-1:rotate-db", database.generate_value(step.step_id))

    assert result.current.version == old.version + 1
    assert result.previous_version == old.version
    assert database.verify(old.value) is True


def test_generate_value_is_backend_specific(database, objectstore, webhook, apikey):
    assert database.generate_value("s").startswith("db-")
    assert objectstore.generate_value("s").startswith("AK")
    assert webhook.generate_value("s").startswith("whsec_")
    assert apikey.generate_value("s").startswith("sk_")


def test_same_idempotency_key_is_reported_as_conflict(database):
    step = Step("rotate-db", "database")
    database.apply(step, "round-1:rotate-db")

    try:
        database.apply(step, "round-1:rotate-db")
    except ConflictError as exc:
        assert exc.result is not None
        assert exc.result.current.version == 2
    else:  # pragma: no cover - the adapter must surface the duplicate
        raise AssertionError("expected a conflict for a replayed key")


def test_transient_failure_is_retryable(database):
    step = Step("rotate-db", "database")
    database.fail_next_apply(TransientError("timeout"))

    try:
        database.apply(step, "round-1:rotate-db")
    except TransientError:
        pass
    else:  # pragma: no cover
        raise AssertionError("expected the injected timeout")

    result = database.apply(step, "round-1:rotate-db")
    assert result.current.version == 2


def test_verify_accepts_a_fresh_credential(database):
    fresh = database.seed("db-fresh")
    clock_advance = timedelta(seconds=1)
    assert database.verify(fresh.value, at=fresh.created_at + clock_advance) is True
