"""Registered mock modules used by stack files.

Every module has the signature ``fn(ctx, args)`` and returns a PAM result
code. ``ctx`` carries per-request state such as the user name and any
previously supplied password token.
"""

from __future__ import annotations

from .codes import (
    PAM_AUTHINFO_UNAVAIL,
    PAM_AUTH_ERR,
    PAM_IGNORE,
    PAM_NEW_AUTHTOK_REQD,
    PAM_PERM_DENIED,
    PAM_SUCCESS,
    PAM_USER_UNKNOWN,
)


class Context:
    """Per-request state passed to every module function."""

    def __init__(self, user="", password=None):
        self.user = user
        self.password = password
        self.first_pass = password
        self.presented_token = None
        self.calls = []
        self.session_ops = []

    def record(self, module, result, **info):
        self.calls.append((module, result, info))

    def called(self, module):
        return any(name == module for name, _, _ in self.calls)


def _has(args, name):
    return name in args


def pam_permit(ctx, args):
    ctx.record("pam_permit", PAM_SUCCESS)
    return PAM_SUCCESS


def pam_deny(ctx, args):
    ctx.record("pam_deny", PAM_AUTH_ERR)
    return PAM_AUTH_ERR


def pam_unix(ctx, args):
    if _has(args, "use_first_pass") or _has(args, "try_first_pass"):
        token = ctx.presented_token if ctx.presented_token is not None else ""
    else:
        token = ctx.password or ""
    if token in ("correct", "newpass"):
        ctx.record("pam_unix", PAM_SUCCESS)
        return PAM_SUCCESS
    if token == "":
        ctx.record("pam_unix", PAM_AUTH_ERR, empty_token=True)
        return PAM_AUTH_ERR
    ctx.record("pam_unix", PAM_AUTH_ERR)
    return PAM_AUTH_ERR


def pam_banned(ctx, args):
    if ctx.user == "banned":
        ctx.record("pam_banned", PAM_PERM_DENIED)
        return PAM_PERM_DENIED
    ctx.record("pam_banned", PAM_SUCCESS)
    return PAM_SUCCESS


def pam_unknown_user(ctx, args):
    if ctx.user not in ("alice", "bob", "root"):
        ctx.record("pam_unknown_user", PAM_USER_UNKNOWN)
        return PAM_USER_UNKNOWN
    ctx.record("pam_unknown_user", PAM_SUCCESS)
    return PAM_SUCCESS


def pam_maxtries(ctx, args):
    result = PAM_AUTH_ERR if _has(args, "fail") else PAM_SUCCESS
    ctx.record("pam_maxtries", result)
    return result


def pam_authinfo(ctx, args):
    result = PAM_AUTHINFO_UNAVAIL if _has(args, "unavailable") else PAM_SUCCESS
    ctx.record("pam_authinfo", result)
    return result


def pam_authtok(ctx, args):
    """Password-phase module; an empty token means it cannot do its work."""
    token = ctx.first_pass
    if not token:
        ctx.record("pam_authtok", PAM_NEW_AUTHTOK_REQD, empty_token=True)
        return PAM_NEW_AUTHTOK_REQD
    ctx.record("pam_authtok", PAM_SUCCESS)
    return PAM_SUCCESS


def pam_session(ctx, args):
    name = args[0] if args else ""
    op = "open"
    for arg in args:
        if arg in ("open", "close"):
            op = arg
    ctx.session_ops.append((name, op))
    if op == "open" and _has(args, "fail"):
        ctx.record("pam_session", PAM_AUTH_ERR)
        return PAM_AUTH_ERR
    ctx.record("pam_session", PAM_SUCCESS)
    return PAM_SUCCESS


def pam_ignore(ctx, args):
    ctx.record("pam_ignore", PAM_IGNORE)
    return PAM_IGNORE


REGISTRY = {
    "pam_permit": pam_permit,
    "pam_deny": pam_deny,
    "pam_unix": pam_unix,
    "pam_banned": pam_banned,
    "pam_unknown_user": pam_unknown_user,
    "pam_maxtries": pam_maxtries,
    "pam_authinfo": pam_authinfo,
    "pam_authtok": pam_authtok,
    "pam_session": pam_session,
    "pam_ignore": pam_ignore,
}
