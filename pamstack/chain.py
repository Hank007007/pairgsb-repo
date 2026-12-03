"""Evaluation of a loaded stack."""

from __future__ import annotations

import os

from .codes import CODE_ACTION, PAM_SUCCESS, ConfigError
from .loader import RefEntry
from .modules import REGISTRY


class Outcome:
    """Accumulates the result of one stack evaluation."""

    def __init__(self):
        self.failure = PAM_SUCCESS

    def record_failure(self, code):
        self.failure = code


def call_module(entry, ctx):
    """Call the registered module for ``entry`` and return its result code."""
    if entry.module == "include":
        return PAM_SUCCESS
    func = REGISTRY.get(entry.module)
    if func is None:
        raise ConfigError("unknown module %r" % entry.module)
    return func(ctx, list(entry.args))


def _action_for(control, code):
    """Look up the configured action for a module result code."""
    name = CODE_ACTION.get(code)
    if name is not None and name in control:
        return control[name]
    if "default" in control:
        return control["default"]
    return "bad"


def _jump(entries, index, count):
    """Return the index reached by advancing ``count`` source lines."""
    origin = entries[index]
    wanted = origin.line_no + count
    for pos in range(index + 1, len(entries)):
        if entries[pos].line_no >= wanted:
            return pos
    return None


def run(entries, ctx, loader=None, phase="auth"):
    """Evaluate the entries of ``phase`` and return the overall result."""
    outcome = Outcome()
    index = 0
    while index < len(entries):
        entry = entries[index]

        if isinstance(entry, RefEntry):
            if entry.phase != phase:
                index += 1
                continue
            result = _run_substack(entry, ctx, phase, loader)
        else:
            if entry.phase != phase:
                index += 1
                continue
            result = call_module(entry, ctx)

        if isinstance(entry.control, dict):
            action = _action_for(entry.control, result)
            if action == "done":
                return PAM_SUCCESS
            if action == "ignore":
                index += 1
                continue
            if action == "reset":
                outcome = Outcome()
                index += 1
                continue
            if isinstance(action, int):
                target = _jump(entries, index, action)
                if target is None:
                    break
                index = target
                continue
            if action == "ok":
                index += 1
                continue
            if result != PAM_SUCCESS:
                outcome.record_failure(result)
            index += 1
            continue

        if entry.control == "required":
            if result != PAM_SUCCESS:
                outcome.record_failure(result)
            index += 1
            continue

        if entry.control == "requisite":
            if result != PAM_SUCCESS:
                outcome.record_failure(result)
            index += 1
            continue

        if entry.control == "sufficient":
            if result == PAM_SUCCESS:
                return PAM_SUCCESS
            index += 1
            continue

        if entry.control == "optional":
            index += 1
            continue

        raise ConfigError("unknown control %r" % (entry.control,))

    return outcome.failure


def _run_substack(entry, ctx, phase, loader):
    if loader is None:
        raise ConfigError("substack %r cannot be resolved" % entry.target)
    stack = loader.load(entry.target, os.path.dirname(entry.origin))
    flat = loader.flatten(stack)
    return run_phase(flat, ctx, phase, loader=loader)


def run_phase(entries, ctx, phase, loader=None):
    """Dispatch a request to the phase-specific evaluator."""
    from . import phases

    return phases.run_phase(entries, ctx, phase, loader=loader)
