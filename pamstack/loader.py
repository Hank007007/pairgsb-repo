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
    entries: list = field(default_factory=list)


@dataclass
class Stack:
    name: str
    path: str
    entries: list = field(default_factory=list)


MAX_DEPTH = 16


def read_text(path):
    with open(path, "r", encoding="utf-8") as handle:
        return handle.read()


def _marker(path):
    return os.path.normcase(os.path.abspath(path))


class Loader:
    """Loads stack files from a stack directory.

    ``root_dir`` is the configured stack directory. A stack name without an
    extension gets the ``.stack`` suffix.
    """

    def __init__(self, root_dir="stacks"):
        self.root_dir = os.path.abspath(root_dir)
        self.loaded_files = []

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
        """Resolve an ``@include`` target to a path on disk.

        Relative targets resolve against the directory of the file that
        contains the directive, never the process working directory.
        """
        if os.path.isabs(target):
            return target
        candidate = os.path.join(base_dir, target)
        if not os.path.isfile(candidate) and not target.endswith(STACK_SUFFIX):
            candidate = os.path.join(base_dir, target + STACK_SUFFIX)
        return candidate

    # -- loading -------------------------------------------------------

    def load(self, name, base_dir=None, _chain=(), _depth=0):
        """Load a stack file, splicing in its ``@include`` directives.

        ``_chain`` holds the files currently open in this load chain and is
        used to diagnose reference cycles; ``_depth`` counts nesting levels
        below the service's top-level stack.
        """
        path = self.resolve(name, base_dir)
        if not os.path.isfile(path):
            raise ConfigError("stack file %r not found" % name)
        if _depth > MAX_DEPTH:
            raise ConfigError("stack nesting deeper than %d levels" % MAX_DEPTH)
        marker = _marker(path)
        if marker in _chain:
            raise ConfigError("reference cycle involving %s" % path)
        chain = _chain + (marker,)
        text = read_text(path)
        self.loaded_files.append(path)
        base = os.path.dirname(path)
        entries = []
        for line_no, line in logical_lines(text):
            stripped = line.strip()
            if not stripped or stripped.startswith("#"):
                continue
            parts = stripped.split()
            if parts[0] == "@include":
                if len(parts) != 2:
                    raise ConfigError(
                        "line %d: @include takes exactly one argument" % line_no
                    )
                target = parts[1]
                child_path = self.resolve_include(target, base)
                child = self.load(
                    child_path,
                    os.path.dirname(child_path),
                    _chain=chain,
                    _depth=_depth + 1,
                )
                entries.extend(child.entries)
                continue
            item = parse_line(line, line_no, source=path)
            if item is not None:
                entries.append(item)
        return Stack(name=os.path.basename(path), path=path, entries=entries)

    def flatten(self, stack, _chain=None, _depth=0):
        """Turn a loaded stack into the entry list the evaluator consumes.

        An ``include`` entry is spliced into the caller's list in place. A
        ``substack`` becomes a :class:`RefEntry` carrying its own flattened
        entries. Missing targets, reference cycles and nesting deeper than
        16 levels are configuration errors reported here, at load time.
        """
        if _chain is None:
            _chain = (_marker(stack.path),)
        flat = []
        for item in stack.entries:
            if item.module in ("include", "substack"):
                child_flat = self._load_reference(item, _chain, _depth)
                if item.module == "include":
                    flat.extend(child_flat)
                else:
                    flat.append(RefEntry(
                        phase=item.phase,
                        control=item.control,
                        target=item.args[0],
                        origin=item.source,
                        line_no=item.line_no,
                        entries=child_flat,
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

    def _load_reference(self, item, chain, depth):
        """Load and flatten the target of an ``include``/``substack`` entry."""
        if not item.args:
            raise ConfigError(
                "line %d: %s entry has no target" % (item.line_no, item.module)
            )
        target = item.args[0]
        base = os.path.dirname(item.source) if item.source else None
        path = self.resolve(target, base)
        if not os.path.isfile(path):
            raise ConfigError(
                "line %d: %s target %r not found" % (item.line_no, item.module, target)
            )
        if depth + 1 > MAX_DEPTH:
            raise ConfigError("stack nesting deeper than %d levels" % MAX_DEPTH)
        marker = _marker(path)
        if marker in chain:
            raise ConfigError("reference cycle involving %s" % path)
        child = self.load(
            path, os.path.dirname(path), _chain=chain, _depth=depth + 1
        )
        return self.flatten(child, _chain=chain + (marker,), _depth=depth + 1)
