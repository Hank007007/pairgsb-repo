"""Exception types raised by fmtward."""

from __future__ import annotations


class FmtwardError(Exception):
    """Base class for all fmtward errors."""


class TemplateSyntaxError(FmtwardError, ValueError):
    """The template text is not well formed."""


class InvalidFieldError(FmtwardError, ValueError):
    """A template refers to a field that is not available."""


class OutputTooLargeError(FmtwardError, ValueError):
    """A rendered body exceeds the output budget."""
