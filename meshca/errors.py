"""Exception hierarchy raised by the issuance service."""

from __future__ import annotations


class MeshcaError(Exception):
    """Base class for every error raised by meshca.

    Every error carries a stable machine-readable ``code`` so that callers do
    not have to match on message text.
    """

    code = "meshca_error"

    def __init__(self, message: str, *, code: str | None = None) -> None:
        super().__init__(message)
        if code is not None:
            self.code = code

    def __str__(self) -> str:  # pragma: no cover - trivial formatting
        return f"[{self.code}] {super().__str__()}"


class RegistrationError(MeshcaError):
    """A workload cannot be mapped to exactly one usable registration entry."""

    code = "registration_error"


class CSRValidationError(MeshcaError):
    """The certificate signing request is not acceptable for signing."""

    code = "csr_invalid"


class IssuanceError(MeshcaError):
    """The signing service cannot fulfil an otherwise well-formed request."""

    code = "issuance_error"
