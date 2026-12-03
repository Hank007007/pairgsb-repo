"""Phase-specific stack evaluation."""

from __future__ import annotations

from . import chain
from .codes import PAM_IGNORE, PAM_SUCCESS, PHASES, ConfigError


def run_auth(entries, ctx, loader=None):
    return chain.run(entries, ctx, loader=loader, phase="auth")


def run_account(entries, ctx, loader=None):
    return chain.run(entries, ctx, loader=loader, phase="account")


def run_session(entries, ctx, loader=None):
    return chain.run(entries, ctx, loader=loader, phase="session")


def run_password(entries, ctx, loader=None):
    """Password phase.

    ``try_first_pass`` and ``use_first_pass`` decide whether the module is
    called with a token from a previous phase.
    """
    total = PAM_SUCCESS
    for entry in entries:
        if entry.phase != "password":
            continue
        args = list(entry.args)
        if "try_first_pass" in args or "use_first_pass" in args:
            if ctx.first_pass is None:
                ctx.first_pass = ""
        result = chain.call_module(entry, ctx)
        if result not in (PAM_SUCCESS, PAM_IGNORE):
            total = result
    return total


_DISPATCH = {
    "auth": run_auth,
    "account": run_account,
    "password": run_password,
    "session": run_session,
}


def run_phase(entries, ctx, phase, loader=None):
    """Evaluate a request for one phase."""
    if phase not in PHASES:
        raise ConfigError("unknown phase %r" % (phase,))
    return _DISPATCH[phase](entries, ctx, loader=loader)
