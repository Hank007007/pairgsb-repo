"""Tenant namespaces and key handling for the shared store."""

import re

GLOB_SPECIALS = "*?[]\\"

_TENANT_RE = re.compile(r"[a-z0-9][a-z0-9_-]{0,31}")


def validate_tenant(tenant):
    """Return True when ``tenant`` is an acceptable namespace name."""
    if not isinstance(tenant, str):
        return False
    return _TENANT_RE.fullmatch(tenant) is not None


def escape_glob(text):
    """Escape the glob metacharacters in ``text`` so it matches literally."""
    out = []
    for ch in text:
        if ch in GLOB_SPECIALS:
            out.append("\\")
        out.append(ch)
    return "".join(out)


def Qualify(tenant, key):
    """Return the fully qualified key for ``key`` inside ``tenant``."""
    if not validate_tenant(tenant):
        raise ValueError("invalid tenant")
    return f"{tenant}:{key}"


def qualify_pattern(tenant, pattern):
    """Constrain a caller pattern to ``tenant`` and escape its glob data."""
    if not validate_tenant(tenant):
        raise ValueError("invalid tenant")
    escaped = "*" if pattern == "*" else escape_glob(pattern)
    return f"{tenant}:{escaped}"
