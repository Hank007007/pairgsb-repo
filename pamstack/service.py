"""Public entry point for the pamchain authentication stack evaluator.

A service is a stack file under the stack directory. ``authenticate`` loads
the service stack, evaluates it for one request and returns a PAM result code.
"""

from __future__ import annotations

import os

from . import chain, phases
from .codes import PHASES, ConfigError
from .loader import Loader
from .modules import Context

_CACHE = {}


class Service:
    """A service stack, cached by name."""

    def __init__(self, name, stack_dir="stacks"):
        self.name = name
        self.stack_dir = stack_dir
        self.loader = Loader(stack_dir)
        self._entries = None
        self._mtime = None

    def _load(self):
        key = self.name
        if key in _CACHE:
            return _CACHE[key]
        path = self.loader.resolve(key, self.stack_dir)
        stack = self.loader.load(key, os.path.dirname(path))
        entries = self.loader.flatten(stack)
        _CACHE[key] = entries
        return entries

    def entries(self):
        return self._load()

    def authenticate(self, user, password=None, phase="auth"):
        """Evaluate this service for ``user`` and return a PAM result code."""
        if phase not in PHASES:
            raise ConfigError("unknown phase %r" % (phase,))
        entries = self._load()
        ctx = Context(user=user, password=password)
        return chain.run(entries, ctx, loader=self.loader)


def authenticate(service, user, password=None, phase="auth", stack_dir="stacks"):
    """Evaluate ``service`` for ``user`` and return a PAM result code."""
    return Service(service, stack_dir=stack_dir).authenticate(
        user, password=password, phase=phase
    )


def check_config(stack_dir="stacks", service="login"):
    """Load and flatten a stack without evaluating it."""
    loader = Loader(stack_dir)
    path = loader.resolve(service, stack_dir)
    return loader.flatten(loader.load(service, os.path.dirname(path)))
