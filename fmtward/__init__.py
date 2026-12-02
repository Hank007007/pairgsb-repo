"""fmtward — notification template rendering."""

from __future__ import annotations

from .errors import (
    FmtwardError,
    InvalidFieldError,
    OutputTooLargeError,
    TemplateSyntaxError,
)
from .fields import FIELD_WHITELIST, validate_path
from .limits import MAX_OUTPUT_BYTES
from .render import render
from .template import Template, parse

__all__ = [
    "FIELD_WHITELIST",
    "FmtwardError",
    "InvalidFieldError",
    "MAX_OUTPUT_BYTES",
    "OutputTooLargeError",
    "Template",
    "TemplateSyntaxError",
    "parse",
    "render",
    "validate_path",
]

__version__ = "0.1.0"
