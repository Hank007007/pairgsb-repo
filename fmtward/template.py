"""Template parsing for fmtward.

A template is turned into a flat sequence of ``("text", str)`` and
``("field", path)`` tokens by :func:`parse`.
"""

from __future__ import annotations

from dataclasses import dataclass

from .errors import TemplateSyntaxError


@dataclass(frozen=True)
class Template:
    """A parsed template."""

    tokens: tuple[tuple[str, str], ...]
    source: str


def parse(source: str) -> Template:
    """Parse *source* into a :class:`Template`."""

    if not isinstance(source, str):
        raise TemplateSyntaxError(f"template must be text, got {type(source).__name__}")

    tokens: list[tuple[str, str]] = []
    literal: list[str] = []
    length = len(source)
    pos = 0

    def flush() -> None:
        if literal:
            tokens.append(("text", "".join(literal)))
            literal.clear()

    while pos < length:
        if source.startswith("{{", pos):
            literal.append("{")
            pos += 2
            continue

        if source.startswith("}}", pos):
            literal.append("}")
            pos += 2
            continue

        char = source[pos]

        if char == "{":
            end = source.find("}", pos + 1)
            if end == -1:
                raise TemplateSyntaxError(
                    f"unclosed placeholder starting at offset {pos}"
                )
            field = source[pos + 1 : end].strip()
            if "{" in source[pos + 1 : end]:
                raise TemplateSyntaxError(
                    f"unexpected '{{' inside placeholder starting at offset {pos}"
                )
            if end + 1 < length and source[end + 1] == "}":
                raise TemplateSyntaxError(
                    f"placeholder at offset {pos} is followed by an unmatched "
                    f"closing brace run at offset {end}"
                )
            if not field:
                raise TemplateSyntaxError(f"empty placeholder at offset {pos}")
            flush()
            tokens.append(("field", field))
            pos = end + 1
            continue

        if char == "}":
            raise TemplateSyntaxError(f"unmatched '}}' at offset {pos}")

        literal.append(char)
        pos += 1

    flush()
    return Template(tokens=tuple(tokens), source=source)
