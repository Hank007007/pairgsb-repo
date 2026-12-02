"""Output budget policy for rendered notification bodies."""

from __future__ import annotations

from .errors import OutputTooLargeError

MAX_OUTPUT_BYTES = 4096


def byte_length(text: str) -> int:
    """Return the UTF-8 encoded size of *text*."""

    return len(text.encode("utf-8"))


def check_size(text: str) -> None:
    """Raise :class:`OutputTooLargeError` when *text* is over budget."""

    size = byte_length(text)
    if size > MAX_OUTPUT_BYTES:
        raise OutputTooLargeError(
            f"rendered body is {size} bytes, budget is {MAX_OUTPUT_BYTES} bytes"
        )
