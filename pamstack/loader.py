"""Stack-file loading, ``@include`` splicing and entry flattening."""

from __future__ import annotations

import os
from dataclasses import dataclass, field

from .codes import ConfigError
from .parser import logical_lines, parse_line

STACK_SUFFIX = ".stack"

# Levels below the service's top-level stack. Opening a 17th file is an error.
MAX_NESTING = 16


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
        self.loaded_paths = set()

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
        """Resolve an ``@include`` target relative to the including file."""
        if os.path.isabs(target):
            return target
        name = target if target.endswith(STACK_SUFFIX) else target + STACK_SUFFIX
        return os.path.join(base_dir, name)

    def _require_file(self, path, description):
        if not os.path.isfile(path):
            raise ConfigError("%s target not found: %s" % (description, path))
        try:
            if not os.access(path, os.R_OK):
                raise ConfigError("%s target not readable: %s" % (description, path))
        except OSError as exc:
            raise ConfigError(
                "%s target unreadable: %s (%s)" % (description, path, exc)
            )

    # -- loading -------------------------------------------------------

    def load(self, name, base_dir=None):
        """Load a stack file, splicing in its ``@include`` directives."""
        path = os.path.abspath(self.resolve(name, base_dir))
        return self._load_stack(path, depth=0, chain=())

    def _load_stack(self, path, depth, chain):
        if depth > MAX_NESTING:
            raise ConfigError(
                "stack nesting deeper than %d levels at %s" % (MAX_NESTING, path)
            )
        if path in chain:
            raise ConfigError("include cycle detected at %s" % path)
        self._require_file(path, "stack")
        text = read_text(path)
        self.loaded_paths.add(path)
        base = os.path.dirname(path)
        chain = chain + (path,)
        entries = []
        for line_no, line in logical_lines(text):
            stripped = line.strip()
            if not stripped or stripped.startswith("#"):
                continue
            if stripped.startswith("@include"):
                parts = stripped.split()
                if len(parts) != 2:
                    raise ConfigError(
                        "line %d: @include takes exactly one argument" % line_no
                    )
                child_path = os.path.abspath(
                    self.resolve_include(parts[1], base)
                )
                child = self._load_stack(child_path, depth + 1, chain)
                entries.extend(child.entries)
                continue
            item = parse_line(line, line_no, source=path)
            if item is not None:
                entries.append(item)
        return Stack(name=os.path.basename(path), path=path, entries=entries)

    def flatten(self, stack):
        """Turn a loaded stack into the entry list the evaluator consumes.

        ``include`` splices the target's entries in place; a ``substack``
        becomes a :class:`RefEntry`. Every other entry becomes a
        :class:`FlatEntry`.
        """
        return self._flatten_entries(stack.entries, depth=0, chain=())

    def _flatten_entries(self, entries, depth, chain):
        flat = []
        for item in entries:
            if item.module in ("include", "substack"):
                if not item.args:
                    raise ConfigError(
                        "line %d: %s names no target"
                        % (item.line_no, item.module)
                    )
                target = item.args[0]
                path = os.path.abspath(
                    self.resolve(target, os.path.dirname(item.source))
                )
                if path in chain:
                    raise ConfigError("include cycle detected at %s" % path)
                if depth + 1 > MAX_NESTING:
                    raise ConfigError(
                        "stack nesting deeper than %d levels at %s"
                        % (MAX_NESTING, path)
                    )
                child_chain = chain + (path,)
                child_stack = self._load_stack(path, depth + 1, chain)
                child_flat = self._flatten_entries(
                    child_stack.entries, depth + 1, child_chain
                )
                if item.module == "substack":
                    flat.append(RefEntry(
                        phase=item.phase,
                        control=item.control,
                        target=target,
                        origin=item.source,
                        line_no=item.line_no,
                    ))
                else:
                    flat.extend(child_flat)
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
