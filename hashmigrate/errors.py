"""Exceptions shared by the credential library."""

from __future__ import annotations


class PepperMissing(Exception):
    """Raised when the pepper version referenced by a record is unavailable."""
