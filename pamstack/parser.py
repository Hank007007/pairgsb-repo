"""Stack-file line parsing: control fields, bracket actions and arguments."""

from __future__ import annotations

from dataclasses import dataclass, field

from .codes import ACTION_CODE, ACTION_WORDS, KEYWORD_CONTROLS, PHASES, ConfigError

# Every action name allowed inside a bracketed control, including the
# fallback ``default`` action.
BRACKET_ACTION_NAMES = tuple(ACTION_CODE) + ("default",)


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

    A physical line continues when its last non-whitespace character is a
    backslash. The backslash and trailing whitespace are removed, leading
    whitespace on the continuation line is discarded and the pieces are
    joined with a single space.
    """
    physical = text.splitlines()
    index = 0
    while index < len(physical):
        line_no = index + 1
        current = physical[index]
        index += 1
        while current.rstrip().endswith("\\"):
            current = current.rstrip()[:-1].rstrip()
            if index >= len(physical):
                break
            following = physical[index]
            index += 1
            current = current + " " + following.lstrip()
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


def _parse_action_value(name, value, line_no):
    if value in ACTION_WORDS:
        if value == "ignore" and name == "ignore":
            raise ConfigError(
                "line %d: action %r cannot take value 'ignore'" % (line_no, name)
            )
        return value
    if value.isdigit():
        return int(value)
    raise ConfigError(
        "line %d: malformed action value %r" % (line_no, value)
    )


def parse_control(token, line_no=0):
    """Parse a control field into a keyword or an action mapping.

    Every action name and value is validated. A bracket list that names
    neither ``success`` nor ``default`` is a configuration error.
    """
    if token in KEYWORD_CONTROLS:
        return token

    if not token.startswith("["):
        raise ConfigError("line %d: unknown control %r" % (line_no, token))
    if not token.endswith("]"):
        raise ConfigError("line %d: unterminated bracketed control" % line_no)

    body = token[1:-1].strip()
    if not body:
        raise ConfigError("line %d: empty bracketed control" % line_no)

    actions = {}
    for piece in body.split():
        if "=" not in piece:
            raise ConfigError(
                "line %d: malformed action %r" % (line_no, piece)
            )
        name, value = piece.split("=", 1)
        if name not in BRACKET_ACTION_NAMES:
            raise ConfigError(
                "line %d: unknown action %r" % (line_no, name)
            )
        actions[name] = _parse_action_value(name, value, line_no)

    if "success" not in actions and "default" not in actions:
        raise ConfigError(
            "line %d: bracketed control needs 'success' or 'default'" % line_no
        )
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
