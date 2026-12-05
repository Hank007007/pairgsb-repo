"""Phase-specific stack evaluation."""

from __future__ import annotations

from . import chain
from .codes import PHASES, ConfigError


def run_auth(entries, ctx, loader=None):
    return chain.run(entries, ctx, loader=loader, phase="auth")


def run_account(entries, ctx, loader=None):
    return chain.run(entries, ctx, loader=loader, phase="account")


def run_session(entries, ctx, loader=None):
    return chain.run(entries, ctx, loader=loader, phase="session")


def run_password(entries, ctx, loader=None):
    """Password phase.

    Token arguments (``try_first_pass`` / ``use_first_pass``) are handled by
    :func:`pamstack.chain.call_module`; result accumulation follows the same
    control rules as the other phases.
    """
    return chain.run(entries, ctx, loader=loader, phase="password")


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
