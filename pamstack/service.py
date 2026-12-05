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
    """A service stack, cached until one of its files changes."""

    def __init__(self, name, stack_dir="stacks"):
        self.name = name
        self.stack_dir = stack_dir
        self.loader = Loader(stack_dir)

    def _load(self):
        key = (self.loader.root_dir, self.name)
        cached = _CACHE.get(key)
        if cached is not None:
            signature, entries, paths = cached
            if self._signature(paths) == signature:
                return entries
        path = self.loader.resolve(self.name, self.stack_dir)
        stack = self.loader.load(self.name, os.path.dirname(path))
        entries = self.loader.flatten(stack)
        signature = self._signature(self.loader.loaded_paths)
        _CACHE[key] = (signature, entries, frozenset(self.loader.loaded_paths))
        return entries

    @staticmethod
    def _signature(paths):
        signature = {}
        for path in paths:
            try:
                signature[path] = os.path.getmtime(path)
            except OSError:
                signature[path] = None
        return signature

    def entries(self):
        return self._load()

    def authenticate(self, user, password=None, phase="auth"):
        """Evaluate this service for ``user`` and return a PAM result code."""
        if phase not in PHASES:
            raise ConfigError("unknown phase %r" % (phase,))
        entries = self._load()
        ctx = Context(user=user, password=password)
        return phases.run_phase(entries, ctx, phase, loader=self.loader)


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
