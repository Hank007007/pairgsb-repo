"""Dependency-aware planning for a rotation round.

A plan is an ordered list of steps derived from the declared dependencies.
See ``docs/rotation.md`` section 3 for the ordering contract.
"""

from __future__ import annotations

from collections import deque
from dataclasses import dataclass, field


class PlannerError(Exception):
    """A plan cannot be produced from the supplied steps."""


class UnknownDependencyError(PlannerError):
    """A step depends on a step that was not declared."""


class CycleError(PlannerError):
    """The dependency graph contains a cycle."""


@dataclass(frozen=True)
class Step:
    """One credential rotation step."""

    step_id: str
    backend: str
    depends_on: tuple[str, ...] = field(default_factory=tuple)

    def __post_init__(self) -> None:
        if isinstance(self.depends_on, str):
            object.__setattr__(self, "depends_on", (self.depends_on,))

    def to_dict(self) -> dict:
        return {
            "step_id": self.step_id,
            "backend": self.backend,
            "depends_on": list(self.depends_on),
        }


def _validate(steps: list[Step]) -> dict[str, Step]:
    by_id: dict[str, Step] = {}
    for step in steps:
        if step.step_id in by_id:
            raise PlannerError(f"duplicate step id: {step.step_id}")
        by_id[step.step_id] = step

    for step in steps:
        for dependency in step.depends_on:
            if dependency == step.step_id:
                raise CycleError(f"{step.step_id} depends on itself")
            if dependency not in by_id:
                raise UnknownDependencyError(
                    f"{step.step_id} depends on unknown step {dependency}"
                )
    return by_id


def topological_order(steps: list[Step]) -> list[Step]:
    """Return the declared steps in dependency order."""
    by_id = _validate(steps)

    indegree = {step.step_id: len(step.depends_on) for step in steps}
    dependents: dict[str, list[str]] = {step.step_id: [] for step in steps}
    for step in steps:
        for dependency in step.depends_on:
            dependents[dependency].append(step.step_id)

    # Seed the queue in declaration order so independent steps keep the
    # relative order in which the caller declared them.
    ready = deque(step.step_id for step in steps if indegree[step.step_id] == 0)
    ordered: list[Step] = []
    while ready:
        step_id = ready.popleft()
        ordered.append(by_id[step_id])
        for dependent in dependents[step_id]:
            indegree[dependent] -= 1
            if indegree[dependent] == 0:
                ready.append(dependent)

    if len(ordered) != len(steps):
        remaining = sorted(set(by_id) - {step.step_id for step in ordered})
        raise CycleError(f"dependency cycle among: {', '.join(remaining)}")
    return ordered


def plan(steps: list[Step]) -> list[Step]:
    """Produce the execution plan for a rotation round."""
    ordered = topological_order(steps)
    return sorted(ordered, key=lambda step: step.backend)
