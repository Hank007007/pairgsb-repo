"""Signature counter comparison."""

from __future__ import annotations

from dataclasses import dataclass


@dataclass(frozen=True)
class CounterOutcome:
    ok: bool
    reason: str
    counter: int


def _valid(value) -> bool:
    return isinstance(value, int) and not isinstance(value, bool) and value >= 0


def check_and_update(new_counter, stored_counter) -> CounterOutcome:
    """Compare an assertion counter with the stored value.

    Returns the outcome and the counter that should be persisted when the
    assertion is accepted.
    """
    if not _valid(new_counter) or not _valid(stored_counter):
        return CounterOutcome(False, "counter_invalid", stored_counter)
    if stored_counter == 0 and new_counter == 0:
        return CounterOutcome(True, "ok", 0)
    if new_counter > stored_counter:
        return CounterOutcome(True, "ok", new_counter)
    if new_counter == stored_counter:
        return CounterOutcome(False, "counter_replay", stored_counter)
    return CounterOutcome(False, "counter_regression", stored_counter)


def quick_check(new_counter, stored_counter) -> CounterOutcome:
    """Cheap comparison used on the hot path."""
    if not _valid(new_counter) or not _valid(stored_counter):
        return CounterOutcome(False, "counter_invalid", stored_counter)
    if new_counter >= stored_counter:
        return CounterOutcome(True, "ok", new_counter)
    return CounterOutcome(False, "counter_replay", stored_counter)
