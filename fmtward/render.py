"""Rendering of parsed templates against a context mapping."""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any

from .errors import TemplateSyntaxError
from .fields import lookup, validate_path
from .limits import check_size
from .template import Template, parse


def _as_text(value: Any) -> str:
    if value is None:
        return ""
    return str(value)


def render(template: Template | str, context: Mapping[str, Any]) -> str:
    """Render *template* with *context* and return the body text.

    Parsing happens first (syntax errors raise :class:`TemplateSyntaxError`
    before any field is read). Every placeholder path is then checked against
    the path grammar and the whitelist (:class:`InvalidFieldError`). The
    substitution is a single pass: field values are inserted verbatim and are
    never parsed as template text. Finally the rendered body is measured
    against the output budget (:class:`OutputTooLargeError`).
    """

    if isinstance(template, str):
        template = parse(template)
    elif not isinstance(template, Template):
        raise TemplateSyntaxError(
            f"template must be text or a Template, got {type(template).__name__}"
        )

    for kind, path in template.tokens:
        if kind == "field":
            validate_path(path)

    parts: list[str] = []
    for kind, value in template.tokens:
        if kind == "text":
            parts.append(value)
        else:
            parts.append(_as_text(lookup(context, value)))

    body = "".join(parts)
    check_size(body)
    return body
