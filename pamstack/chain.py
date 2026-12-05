"""Evaluation of a loaded stack."""

from __future__ import annotations

import os

from .codes import (
    CODE_ACTION,
    PAM_AUTH_ERR,
    PAM_IGNORE,
    PAM_SUCCESS,
    ConfigError,
    higher_priority,
)
from .loader import FlatEntry, RefEntry
from .modules import REGISTRY


class Outcome:
    """Accumulates the result of one stack evaluation."""

    def __init__(self):
        self.failure = None
        self.had_success = False

    def record_failure(self, code):
        if self.failure is None or higher_priority(code, self.failure):
            self.failure = code

    def record_success(self):
        self.had_success = True

    def reset(self):
        self.failure = None

    def result(self):
        if self.failure is not None:
            return self.failure
        if self.had_success:
            return PAM_SUCCESS
        return PAM_IGNORE


def call_module(entry, ctx):
    """Call the registered module for ``entry`` and return its result code.

    Password-token arguments are handled here so a module is never handed an
    empty placeholder for a missing token.
    """
    args = list(entry.args)
    if "try_first_pass" in args:
        if ctx.first_pass is None:
            return PAM_IGNORE
        ctx.presented_token = ctx.first_pass
    elif "use_first_pass" in args:
        if ctx.first_pass is None:
            return PAM_AUTH_ERR
        ctx.presented_token = ctx.first_pass
    else:
        ctx.presented_token = None

    func = REGISTRY.get(entry.module)
    if func is None:
        raise ConfigError("unknown module %r" % entry.module)
    return func(ctx, args)


def _action_for(control, code):
    """Look up the configured action for a module result code."""
    name = CODE_ACTION.get(code)
    if name is not None and name in control:
        return control[name]
    if "default" in control:
        return control["default"]
    return "bad"


def _remaining_requisite(entries, index, phase):
    """Whether a literal ``requisite`` entry still comes after ``index``."""
    for pos in range(index + 1, len(entries)):
        candidate = entries[pos]
        if candidate.phase == phase and candidate.control == "requisite":
            return True
    return False


def _jump(entries, index, count, phase):
    """Advance ``count`` evaluated entries of ``phase`` after ``index``.

    Jumps count entries after include expansion, not physical source lines.
    Entries of other phases are skipped rather than counted.
    """
    skipped = 0
    for pos in range(index + 1, len(entries)):
        if entries[pos].phase != phase:
            continue
        if skipped == count:
            return pos
        skipped += 1
    return None


def _close_sessions(opened, ctx):
    """Send ``close`` to opened session modules in reverse open order."""
    for entry in reversed(opened):
        close_entry = FlatEntry(
            phase=entry.phase,
            control=entry.control,
            module=entry.module,
            args=_close_args(entry.args),
            origin=entry.origin,
            line_no=entry.line_no,
        )
        call_module(close_entry, ctx)


def _close_args(args):
    args = list(args)
    if "open" in args:
        args[args.index("open")] = "close"
        return args
    return args + ["close"]


def run(entries, ctx, loader=None, phase="auth"):
    """Evaluate the entries of ``phase`` and return the overall result."""
    outcome = Outcome()
    opened = []
    index = 0
    abort_result = None
    while index < len(entries):
        entry = entries[index]
        if entry.phase != phase:
            index += 1
            continue

        if isinstance(entry, RefEntry):
            result = _run_substack(entry, ctx, phase, loader)
        else:
            result = call_module(entry, ctx)

        if phase == "session" and result == PAM_SUCCESS and _requests_open(entry):
            opened.append(entry)

        control = entry.control
        if isinstance(control, dict):
            action = _action_for(control, result)
            if action == "done":
                outcome.record_success()
                abort_result = PAM_SUCCESS
                break
            if action == "ignore":
                index += 1
                continue
            if action == "reset":
                outcome.reset()
                outcome.record_success()
                index += 1
                continue
            if isinstance(action, int):
                target = _jump(entries, index, action, phase)
                if target is None:
                    break
                index = target
                continue
            if action == "ok":
                if result == PAM_IGNORE:
                    index += 1
                    continue
                outcome.record_success()
                index += 1
                continue
            if result == PAM_IGNORE:
                index += 1
                continue
            outcome.record_failure(result)
            index += 1
            continue

        if control == "required":
            if result == PAM_IGNORE:
                index += 1
                continue
            if result != PAM_SUCCESS:
                outcome.record_failure(result)
            else:
                outcome.record_success()
            index += 1
            continue

        if control == "requisite":
            if result == PAM_IGNORE:
                index += 1
                continue
            if result != PAM_SUCCESS:
                outcome.record_failure(result)
                abort_result = result
                break
            outcome.record_success()
            index += 1
            continue

        if control == "sufficient":
            if result == PAM_SUCCESS:
                outcome.record_success()
                later_requisite = _remaining_requisite(entries, index, phase)
                if (
                    phase not in ("account", "session")
                    and outcome.failure is None
                    and not later_requisite
                ):
                    abort_result = PAM_SUCCESS
                    break
                index += 1
                continue
            if result != PAM_IGNORE:
                outcome.record_failure(result)
            index += 1
            continue

        if control == "optional":
            if result == PAM_SUCCESS:
                outcome.record_success()
            index += 1
            continue

        raise ConfigError("unknown control %r" % (control,))

    if phase == "session":
        _close_sessions(opened, ctx)
    if abort_result is not None:
        return abort_result
    return outcome.result()

def _requests_open(entry):
    return isinstance(entry, FlatEntry) and "open" in entry.args


def _run_substack(entry, ctx, phase, loader):
    if loader is None:
        raise ConfigError("substack %r cannot be resolved" % entry.target)
    stack = loader.load(entry.target, os.path.dirname(entry.origin))
    flat = loader.flatten(stack)
    return run(flat, ctx, loader=loader, phase=phase)


def run_phase(entries, ctx, phase, loader=None):
    """Dispatch a request to the phase-specific evaluator."""
    from . import phases

    return phases.run_phase(entries, ctx, phase, loader=loader)
