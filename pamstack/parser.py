"""Stack-file line parsing: control fields, bracket actions and arguments."""

from __future__ import annotations

from dataclasses import dataclass, field

from .codes import KEYWORD_CONTROLS, PHASES, ConfigError

ACTION_WORDS = ("ok", "done", "bad", "ignore", "reset")

# Action names carried into the mapping produced by :func:`parse_control`.
BRACKET_ACTIONS = ("success", "default")


@dataclass
class Entry:
    """One logical entry from a stack file.

    ``control`` is either a keyword control string or a mapping of action
    names to action values for a bracketed control.
    """

    phase: str
    control: str | dict
    module: str
    args: list = field(default_factory=list)
    line_no: int = 0
    source: str = ""

    @property
    def actions(self):
        """The action mapping for a bracketed control, else ``None``."""
        return self.control if isinstance(self.control, dict) else None


def logical_lines(text):
    """Yield ``(line_no, line)`` pairs, joining backslash continuations.

    A physical line continues on the next one when it ends with a backslash
    written directly after a non-space character. An indented continuation
    line is not joined.
    """
    physical = text.splitlines()
    index = 0
    while index < len(physical):
        line_no = index + 1
        current = physical[index]
        index += 1
        while current.endswith("\\") and not current.endswith(" \\"):
            current = current[:-1]
            if index >= len(physical):
                break
            following = physical[index]
            index += 1
            if following[:1].isspace():
                continue
            current = current + following
        yield line_no, current


def _gather_control(parts, start):
    """Join the whitespace-separated pieces of a bracketed control.

    Returns the control token and the index of the module word.
    """
    token = parts[start]
    index = start + 1
    while not token.endswith("]") and index < len(parts):
        token = token + " " + parts[index]
        index += 1
    return token, index


def parse_control(token, line_no=0):
    """Parse a control field into a keyword or an action mapping.

    The bracket list may name any module result; only ``success`` and
    ``default`` are kept in the mapping.
    """
    if token in KEYWORD_CONTROLS:
        return token

    if not token.startswith("["):
        raise ConfigError("line %d: unknown control %r" % (line_no, token))

    body = token[1:-1] if token.endswith("]") else token[1:]

    actions = {}
    for piece in body.split():
        if "=" not in piece:
            continue
        name, value = piece.split("=", 1)
        if name not in BRACKET_ACTIONS:
            continue
        if value in ACTION_WORDS:
            actions[name] = value
        elif value.isdigit():
            actions[name] = int(value)
    return actions


def parse_line(line, line_no=0, source=""):
    """Parse one logical line into an :class:`Entry`, or ``None``.

    Blank lines and ``#`` comments yield ``None``.
    """
    stripped = line.strip()
    if not stripped or stripped.startswith("#"):
        return None

    parts = stripped.split()
    phase = parts[0]
    if phase not in PHASES:
        raise ConfigError("line %d: unknown module type %r" % (line_no, phase))
    if len(parts) < 3:
        raise ConfigError("line %d: incomplete entry" % line_no)

    if parts[1].startswith("["):
        token, module_index = _gather_control(parts, 1)
        control = parse_control(token, line_no)
    else:
        control = parse_control(parts[1], line_no)
        module_index = 2

    if module_index >= len(parts):
        raise ConfigError("line %d: entry has no module" % line_no)

    return Entry(
        phase=phase,
        control=control,
        module=parts[module_index],
        args=parts[module_index + 1:],
        line_no=line_no,
        source=source,
    )
