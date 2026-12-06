"""Public entry point for the pamchain authentication stack evaluator.

A service is a stack file under the stack directory. ``authenticate`` loads
the service stack, evaluates it for one request and returns a PAM result code.
"""

from __future__ import annotations

import os

from . import phases
from .codes import PHASES, ConfigError
from .loader import Loader
from .modules import Context


class Service:
    """A service stack, reloaded whenever an underlying file changes."""

    def __init__(self, name, stack_dir="stacks"):
        self.name = name
        self.stack_dir = stack_dir
        self.loader = Loader(stack_dir)
        self._entries = None
        self._file_mtimes = {}

    def _load(self):
        if self._entries is not None and not self._stale():
            return self._entries
        self.loader.loaded_files = []
        path = self.loader.resolve(self.name, self.stack_dir)
        stack = self.loader.load(self.name, os.path.dirname(path))
        entries = self.loader.flatten(stack)
        self._file_mtimes = {}
        for loaded in self.loader.loaded_files:
            try:
                self._file_mtimes[loaded] = os.path.getmtime(loaded)
            except OSError:
                self._file_mtimes[loaded] = None
        self._entries = entries
        return entries

    def _stale(self):
        for path, mtime in self._file_mtimes.items():
            try:
                current = os.path.getmtime(path)
            except OSError:
                current = None
            if current != mtime:
                return True
        return False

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
