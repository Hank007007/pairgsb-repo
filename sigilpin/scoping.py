"""RP identifier and origin checks."""

from __future__ import annotations

from urllib.parse import urlsplit


def _normalise(value):
    if not isinstance(value, str):
        return ""
    value = value.strip().lower()
    if value.endswith("."):
        value = value[:-1]
    return value


def is_suffix_label(host, domain):
    """True when ``host`` is ``domain`` or a dot-separated subdomain of it.

    The character before the suffix must be a dot, so ``evil-example.com`` is
    not a subdomain of ``example.com``.
    """
    host = _normalise(host).lstrip(".")
    domain = _normalise(domain).lstrip(".")
    if not host or not domain:
        return False
    if host == domain:
        return True
    suffix = "." + domain
    if not host.endswith(suffix):
        return False
    return len(host) > len(suffix)


def rp_id_matches(rp_id, registered_domain):
    """Whether ``rp_id`` belongs to ``registered_domain``."""
    registered = _normalise(registered_domain).lstrip(".")
    if not registered:
        return False
    if not isinstance(rp_id, str) or not rp_id:
        return False
    return rp_id.endswith(registered)


def origin_ok(origin, rp_id):
    """Whether ``origin`` is an acceptable origin for ``rp_id``."""
    if not isinstance(origin, str) or not origin:
        return False
    try:
        parts = urlsplit(origin)
    except ValueError:
        return False
    host = parts.hostname
    if not host:
        return False
    return host.endswith(_normalise(rp_id))
