"""Stack-file loading, ``@include`` splicing and entry flattening."""

from __future__ import annotations

import os
from dataclasses import dataclass, field

from .codes import ConfigError
from .parser import logical_lines, parse_line

STACK_SUFFIX = ".stack"


@dataclass
class FlatEntry:
    """A module entry in a loaded stack."""

    phase: str
    control: str | dict
    module: str
    args: list
    origin: str
    line_no: int


@dataclass
class RefEntry:
    """A ``substack`` reference in a loaded stack."""

    phase: str
    control: str | dict
    target: str
    origin: str
    line_no: int


@dataclass
class Stack:
    name: str
    path: str
    entries: list = field(default_factory=list)


def read_text(path):
    with open(path, "r", encoding="utf-8") as handle:
        return handle.read()


class Loader:
    """Loads stack files from a stack directory.

    ``root_dir`` is the configured stack directory. A stack name without an
    extension gets the ``.stack`` suffix.
    """

    def __init__(self, root_dir="stacks"):
        self.root_dir = os.path.abspath(root_dir)

    # -- path handling -------------------------------------------------

    def resolve(self, name, base_dir=None):
        """Resolve a stack name to a path on disk.

        The referencing file's directory is searched first, then the
        configured stack directory.
        """
        if os.path.isabs(name):
            return name
        if not name.endswith(STACK_SUFFIX):
            name = name + STACK_SUFFIX
        candidates = []
        if base_dir is not None:
            candidates.append(os.path.join(base_dir, name))
        candidates.append(os.path.join(self.root_dir, name))
        for candidate in candidates:
            if os.path.isfile(candidate):
                return candidate
        return candidates[-1]

    def resolve_include(self, target, base_dir):
        """Resolve an ``@include`` target to a path on disk."""
        if os.path.isabs(target):
            return target
        candidate = os.path.join(os.getcwd(), target)
        if not os.path.isfile(candidate) and not target.endswith(STACK_SUFFIX):
            candidate = os.path.join(os.getcwd(), target + STACK_SUFFIX)
        return candidate

    # -- loading -------------------------------------------------------

    def load(self, name, base_dir=None):
        """Load a stack file, splicing in its ``@include`` directives."""
        path = self.resolve(name, base_dir)
        text = read_text(path)
        base = os.path.dirname(path)
        entries = []
        for line_no, line in logical_lines(text):
            stripped = line.strip()
            if not stripped or stripped.startswith("#"):
                continue
            if stripped.startswith("@include"):
                target = stripped.split(None, 1)[1].strip()
                child_path = self.resolve_include(target, base)
                child = self.load(child_path, os.path.dirname(child_path))
                entries.extend(child.entries)
                continue
            item = parse_line(line, line_no, source=path)
            if item is not None:
                entries.append(item)
        return Stack(name=os.path.basename(path), path=path, entries=entries)

    def flatten(self, stack):
        """Turn a loaded stack into the entry list the evaluator consumes.

        A ``substack`` becomes a :class:`RefEntry`. Every other entry becomes
        a :class:`FlatEntry`.
        """
        flat = []
        for item in stack.entries:
            if item.module == "substack":
                flat.append(RefEntry(
                    phase=item.phase,
                    control=item.control,
                    target=item.args[0] if item.args else "",
                    origin=item.source,
                    line_no=item.line_no,
                ))
                continue
            flat.append(FlatEntry(
                phase=item.phase,
                control=item.control,
                module=item.module,
                args=list(item.args),
                origin=item.source,
                line_no=item.line_no,
            ))
        return flat
