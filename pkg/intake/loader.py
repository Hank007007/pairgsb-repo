"""Public entry point for the intake layer.

``load_blob`` is the only function callers outside this package normally
need.  The rest of the module deals with reading and normalising the
allowlist configuration.
"""

import os

from ..errors import PolicyError, RegistryLookupError
from ..opvm.dispatch import Machine
from ..policy.allowlist import Allowlist

DEFAULT_CONFIG = os.path.join(
    os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))),
    "config",
    "allowlist.yaml",
)


def _scalar(text):
    text = text.strip()
    if len(text) >= 2 and text[0] == text[-1] and text[0] in ("'", '"'):
        return text[1:-1]
    return text


def _parse_config(text):
    """Parse the configuration format used by ``config/allowlist.yaml``.

    A top-level mapping whose values are either a list of scalars (``allow``)
    or a one-level mapping of scalars (``persistent``).  Only the subset of
    YAML needed for that shape is understood; the parser keeps the project
    free of third-party dependencies.
    """
    data = {}
    section = None
    for raw in text.splitlines():
        line = raw.rstrip()
        stripped = line.strip()
        if not stripped or stripped.startswith("#"):
            continue
        indent = len(line) - len(line.lstrip())
        if stripped.startswith("- "):
            if not isinstance(data.get(section), list):
                raise PolicyError("config list item outside a list")
            data[section].append(_scalar(stripped[2:]))
            continue
        key, sep, value = stripped.partition(":")
        if not sep:
            raise PolicyError("config line is not a mapping")
        key = key.strip()
        value = value.strip()
        if indent == 0:
            section = key
            if value == "[]":
                data[key] = []
                section = None
            elif value == "{}":
                data[key] = {}
                section = None
            elif value:
                data[key] = _scalar(value)
                section = None
            else:
                data[key] = []
            continue
        if section is None:
            raise PolicyError("config nested value without a parent key")
        if isinstance(data.get(section), list):
            if data[section]:
                raise PolicyError("config mixes list and mapping values")
            data[section] = {}
        data[section][key] = _scalar(value)
    return data


def _read_config(path):
    with open(path, "rb") as handle:
        return _parse_config(handle.read().decode("utf-8"))


def _normalize_entries(raw_entries):
    """Return allowlist entries exactly as spelled in the config file.

    Exact names and namespace entries (``module.*``) are kept verbatim:
    the trailing ``*`` is the only signal that an entry is a namespace
    entry and the matcher in :mod:`pkg.policy.allowlist` implements the
    direct-members-only rule from ``docs/pickle-policy.md`` section 2.4.
    Rewriting a namespace entry into a bare prefix would lose that
    distinction (policy section 2.1).
    """
    result = []
    for item in raw_entries:
        text = str(item).strip()
        result.append(text)
    return result


class Settings:
    """Resolved configuration for one intake."""

    def __init__(self, entries, persistent):
        self.entries = tuple(entries)
        self.persistent = dict(persistent or {})

    @property
    def allowlist(self):
        return Allowlist.from_texts(self.entries)


def load_settings(path=None):
    """Read and normalise the allowlist configuration."""
    path = path or DEFAULT_CONFIG
    data = _read_config(path)
    if not isinstance(data, dict):
        raise PolicyError("config root must be a mapping")
    raw_entries = data.get("allow") or []
    if not isinstance(raw_entries, list):
        raise PolicyError("config 'allow' must be a list")
    persistent = data.get("persistent") or {}
    if not isinstance(persistent, dict):
        raise PolicyError("config 'persistent' must be a mapping")
    return Settings(_normalize_entries(raw_entries), persistent)


def persistent_load(settings, pid):
    """Map a persistent id onto the object registered for it.

    An id absent from the ``persistent`` mapping is fatal: the whole blob
    is refused with :class:`~pkg.errors.RegistryLookupError` instead of
    substituting the id string and continuing (policy section 7.2).
    The id is kept on the exception instance, never in its message.
    """
    try:
        return settings.persistent[pid]
    except KeyError:
        raise RegistryLookupError(pid) from None


def _build_machine(settings):
    return Machine(
        settings.allowlist,
        persistent_load=lambda pid: persistent_load(settings, pid),
    )


def load_blob(data, settings=None):
    """Decode ``data`` (bytes) into an object.

    ``settings`` is normally omitted; a caller may pass an already-built
    :class:`Settings` to avoid re-reading the config file.
    """
    if not isinstance(data, (bytes, bytearray)):
        raise TypeError("load_blob expects bytes")
    if settings is None:
        settings = load_settings()
    machine = _build_machine(settings)
    return machine.execute(bytes(data))


def load_file(path, settings=None):
    """Read ``path`` and decode its contents."""
    with open(path, "rb") as handle:
        return load_blob(handle.read(), settings=settings)
