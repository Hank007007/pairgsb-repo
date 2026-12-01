"""Entry normalisation and matching helpers.

Config entries may name a class (``module.Class``) or a whole namespace
(``module.*``).  They are carried as the strings the config file holds and
compared by :func:`is_allowed`.
"""

import importlib

from ..errors import PolicyError

# Legacy spellings still found in blobs produced by older nodes.
_MODULE_ALIASES = {
    "__builtin__": "builtins",
    "exceptions": "builtins",
    "copy_reg": "copyreg",
}


def parse_entries(texts):
    """Normalise the raw config strings into comparable entries."""
    entries = []
    for text in texts:
        if not isinstance(text, str) or not text.strip():
            raise PolicyError("allowlist entry must be a non-empty string")
        text = text.strip()
        if "." not in text:
            raise PolicyError("allowlist entry is not qualified")
        entries.append(text)
    return entries


def normalize_module(module):
    """Map legacy module spellings onto their current names."""
    return _MODULE_ALIASES.get(module, module)


def qualify(obj):
    """Return ``(module, qualname)`` for a live object."""
    module = getattr(obj, "__module__", None)
    name = getattr(obj, "__qualname__", None) or getattr(obj, "__name__", None)
    if not isinstance(module, str) or not isinstance(name, str):
        raise PolicyError("object has no importable name")
    return normalize_module(module), name


def policy_target(obj_or_name):
    """Return the dotted name the policy should see for a candidate.

    A ``(module, name)`` pair is joined as-is.  A string that already looks
    like a dotted path is used verbatim.  Anything else is qualified through
    its ``__module__`` / ``__qualname__`` attributes.
    """
    if isinstance(obj_or_name, tuple) and len(obj_or_name) == 2:
        return "%s.%s" % (normalize_module(obj_or_name[0]), obj_or_name[1])
    if isinstance(obj_or_name, str):
        return obj_or_name
    module, name = qualify(obj_or_name)
    return "%s.%s" % (module, name)


def resolve_global(module, name):
    """Import ``module`` and fetch ``name`` from it.

    Only attributes reachable directly from the module are considered; a
    dotted ``name`` is rejected rather than walked.  Error messages never
    repeat the names they were given.
    """
    if not isinstance(module, str) or not isinstance(name, str):
        raise PolicyError("global reference must be textual")
    if "." in name:
        raise PolicyError("global name is not a direct member")
    canonical = normalize_module(module)
    try:
        mod = importlib.import_module(canonical)
    except Exception as exc:
        raise PolicyError(
            "referenced module cannot be imported (%s)" % (type(exc).__name__,)
        ) from None
    try:
        return getattr(mod, name)
    except AttributeError:
        raise PolicyError("module has no such attribute") from None


class Allowlist:
    """Ordered collection of parsed entries."""

    def __init__(self, entries):
        self.entries = tuple(entries)

    @classmethod
    def from_texts(cls, texts):
        return cls(parse_entries(texts))

    def describe(self):
        return list(self.entries)


def is_allowed(target, entries):
    """Return ``True`` when ``target`` is covered by ``entries``.

    ``target`` is the dotted name produced by :func:`policy_target`.

    The two entry shapes from the configuration are handled differently
    (see ``docs/pickle-policy.md`` sections 2.1 and 2.4):

    * an exact entry (no trailing ``*``) matches exactly one dotted
      name, so ``datetime.date`` does not cover ``datetime.datetime``;
    * a namespace entry ending in ``.*`` covers ``prefix`` followed by
      exactly one component: ``x.Thing`` is covered, ``x.sub.Thing``
      is not.  Matching is component-wise, never a raw character prefix.
    """
    if not isinstance(target, str):
        raise PolicyError("policy target must be text")
    for entry in entries:
        if not isinstance(entry, str):
            continue
        entry = entry.strip()
        if not entry:
            continue
        if entry.endswith(".*"):
            prefix = entry[:-1]
            if not target.startswith(prefix):
                continue
            remainder = target[len(prefix):]
            if remainder and "." not in remainder:
                return True
        elif target == entry:
            return True
    return False
