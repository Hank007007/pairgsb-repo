"""Rendering of parsed templates against a context mapping."""

from __future__ import annotations

from collections.abc import Mapping
from typing import Any

from .errors import OutputTooLargeError
from .fields import _lookup
from .limits import MAX_OUTPUT_BYTES, byte_length
from .template import Template, parse

MAX_EXPANSION_PASSES = 8


def _as_text(value: Any) -> str:
    if value is None:
        return ""
    return str(value)


def _render_once(template: Template | str, context: Mapping[str, Any]) -> str:
    if isinstance(template, str):
        template = parse(template)

    if byte_length(template.source) > MAX_OUTPUT_BYTES:
        raise OutputTooLargeError(
            f"template is {byte_length(template.source)} bytes, "
            f"budget is {MAX_OUTPUT_BYTES} bytes"
        )

    parts: list[str] = []
    for kind, value in template.tokens:
        if kind == "text":
            parts.append(value)
        else:
            parts.append(_as_text(_lookup(context, value)))

    body = "".join(parts)
    return body.replace("{{", "{").replace("}}", "}")


def render(template: Template | str, context: Mapping[str, Any]) -> str:
    """Render *template* with *context* and return the body text."""

    expanded = _render_once(template, context)

    # A rendered body may itself contain stored snippets, so keep resolving
    # until the text is stable.
    for _ in range(MAX_EXPANSION_PASSES):
        if "{" not in expanded and "}" not in expanded:
            break
        try:
            following = _render_once(expanded, context)
        except Exception:
            break
        if following == expanded:
            break
        expanded = following
    return expanded
