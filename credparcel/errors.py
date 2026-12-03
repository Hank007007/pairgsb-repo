"""Public error type for credparcel."""

from __future__ import annotations


class LeaseError(Exception):
    """Raised when a lease operation is refused.

    ``code`` is stable and machine-readable; callers branch on it rather than
    on the message.
    """

    def __init__(self, code: str, message: str = "") -> None:
        self.code = code
        self.message = message or code
        super().__init__(f"{code}: {self.message}" if message else code)
