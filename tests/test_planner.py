"""Planner behaviour on single-step and validation inputs."""

import pytest

from rotorch.planner import CycleError, Step, UnknownDependencyError, plan


def test_plan_of_a_single_step_returns_that_step():
    steps = [Step("rotate-db", "database")]

    ordered = plan(steps)

    assert [step.step_id for step in ordered] == ["rotate-db"]


def test_plan_contains_every_declared_step_once():
    steps = [
        Step("rotate-webhook", "webhook"),
        Step("rotate-key", "apikey"),
    ]

    ordered = plan(steps)

    assert sorted(step.step_id for step in ordered) == [
        "rotate-key",
        "rotate-webhook",
    ]
    assert len(ordered) == 2


def test_plan_preserves_step_fields():
    step = Step("rotate-db", "database")
    (planned,) = plan([step])

    assert planned == step
    assert planned.to_dict() == {
        "step_id": "rotate-db",
        "backend": "database",
        "depends_on": [],
    }


def test_plan_rejects_unknown_dependency():
    steps = [Step("rotate-db", "database", depends_on=("rotate-missing",))]
    with pytest.raises(UnknownDependencyError):
        plan(steps)


def test_plan_rejects_cycles():
    steps = [
        Step("rotate-a", "apikey", depends_on=("rotate-b",)),
        Step("rotate-b", "webhook", depends_on=("rotate-a",)),
    ]
    with pytest.raises(CycleError):
        plan(steps)
