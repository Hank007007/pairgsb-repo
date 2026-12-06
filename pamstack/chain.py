"""Evaluation of a loaded stack."""

from __future__ import annotations

from .codes import (
    CODE_ACTION,
    PAM_ABORT,
    PAM_ACCT_EXPIRED,
    PAM_AUTHINFO_UNAVAIL,
    PAM_AUTH_ERR,
    PAM_CRED_EXPIRED,
    PAM_CRED_INSUFFICIENT,
    PAM_CRED_UNAVAIL,
    PAM_IGNORE,
    PAM_MAXTRIES,
    PAM_PERM_DENIED,
    PAM_SESSION_ERR,
    PAM_SUCCESS,
    PAM_TRY_AGAIN,
    PAM_USER_UNKNOWN,
    ConfigError,
)
from .loader import RefEntry
from .modules import REGISTRY

# Failure precedence, highest priority first (stack-semantics 7.1).
FAILURE_PRIORITY = (
    PAM_ABORT,
    PAM_PERM_DENIED,
    PAM_ACCT_EXPIRED,
    PAM_AUTHINFO_UNAVAIL,
    PAM_USER_UNKNOWN,
    PAM_MAXTRIES,
    PAM_AUTH_ERR,
    PAM_CRED_INSUFFICIENT,
    PAM_CRED_UNAVAIL,
    PAM_CRED_EXPIRED,
    PAM_SESSION_ERR,
    PAM_TRY_AGAIN,
)

_PRIORITY = {code: rank for rank, code in enumerate(FAILURE_PRIORITY)}


def _priority_key(code):
    return (_PRIORITY.get(code, len(_PRIORITY)), code)


class Outcome:
    """Accumulates the result of one stack evaluation."""

    def __init__(self):
        self.failures = []
        self.succeeded = False

    def record_failure(self, code):
        if code in (PAM_SUCCESS, PAM_IGNORE):
            return
        self.failures.append(code)

    def record_success(self):
        self.succeeded = True

    def reset(self):
        self.failures = []

    def result(self):
        if self.failures:
            return min(self.failures, key=_priority_key)
        if self.succeeded:
            return PAM_SUCCESS
        return PAM_IGNORE


def call_module(entry, ctx):
    """Call the registered module for ``entry`` and return its result code."""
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


def _jump_target(entries, index, count, phase):
    """Return the index reached by jumping ``count`` entries forward.

    Jumps count evaluated entries of the current phase, after ``include``
    expansion. ``count=0`` means the next entry of this phase. Returns
    ``None`` when the jump lands past the end of the stack.
    """
    pos = index
    remaining = count
    while True:
        target = None
        for candidate in range(pos + 1, len(entries)):
            if entries[candidate].phase == phase:
                target = candidate
                break
        if target is None:
            return None
        if remaining == 0:
            return target
        remaining -= 1
        pos = target


def _requisite_remains(entries, index, phase):
    """Whether a ``requisite`` entry of ``phase`` remains after ``index``."""
    for later in entries[index + 1:]:
        if later.phase == phase and later.control == "requisite":
            return True
    return False


def _phase_module_result(entry, ctx, phase):
    """Call the module for ``entry``, honouring password token arguments.

    Returns ``None`` when the entry must be treated as IGNORE without
    calling the module (``try_first_pass`` with no available token).
    """
    if phase == "password":
        if "try_first_pass" in entry.args and not ctx.first_pass:
            return None
        if "use_first_pass" in entry.args and not ctx.first_pass:
            return PAM_AUTH_ERR
    return call_module(entry, ctx)


def _close_sessions(opened, ctx):
    """Close every successfully opened session module, in reverse order."""
    for entry in reversed(opened):
        args = ["close" if arg == "open" else arg for arg in entry.args]
        if "close" not in args:
            args.append("close")
        REGISTRY[entry.module](ctx, args)


def run(entries, ctx, loader=None, phase="auth"):
    """Evaluate the entries of ``phase`` and return the overall result."""
    outcome = Outcome()
    opened = []
    try:
        index = 0
        while index < len(entries):
            entry = entries[index]
            if entry.phase != phase:
                index += 1
                continue

            if isinstance(entry, RefEntry):
                result = _run_substack(entry, ctx, phase, loader)
            else:
                result = _phase_module_result(entry, ctx, phase)
                if result is None:
                    index += 1
                    continue
                if (
                    phase == "session"
                    and result == PAM_SUCCESS
                    and "close" not in entry.args
                ):
                    opened.append(entry)

            control = entry.control
            if isinstance(control, dict):
                action = _action_for(control, result)
                if action == "done":
                    return PAM_SUCCESS
                if isinstance(action, int):
                    target = _jump_target(entries, index, action, phase)
                    if target is None:
                        break
                    index = target
                    continue
                if action == "ok":
                    outcome.record_success()
                elif action == "reset":
                    outcome.reset()
                    outcome.record_success()
                elif action == "ignore":
                    pass
                elif action == "bad":
                    outcome.record_failure(result)
                else:
                    raise ConfigError("unknown action %r" % (action,))
                index += 1
                continue

            if control == "required":
                if result == PAM_SUCCESS:
                    outcome.record_success()
                elif result != PAM_IGNORE:
                    outcome.record_failure(result)
                index += 1
                continue

            if control == "requisite":
                if result == PAM_SUCCESS:
                    outcome.record_success()
                elif result != PAM_IGNORE:
                    return result
                index += 1
                continue

            if control == "sufficient":
                if result == PAM_SUCCESS:
                    outcome.record_success()
                    if (
                        phase in ("auth", "password")
                        and not outcome.failures
                        and not _requisite_remains(entries, index, phase)
                    ):
                        return PAM_SUCCESS
                index += 1
                continue

            if control == "optional":
                if result == PAM_SUCCESS:
                    outcome.record_success()
                index += 1
                continue

            raise ConfigError("unknown control %r" % (control,))
    finally:
        if phase == "session":
            _close_sessions(opened, ctx)
    return outcome.result()


def _run_substack(entry, ctx, phase, loader):
    return run(entry.entries, ctx, loader=loader, phase=phase)


def run_phase(entries, ctx, phase, loader=None):
    """Dispatch a request to the phase-specific evaluator."""
    from . import phases

    return phases.run_phase(entries, ctx, phase, loader=loader)
