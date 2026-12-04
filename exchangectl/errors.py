"""Exception hierarchy used across the exchange service."""


class ExchangeError(Exception):
    """Base class for errors that abort a token exchange."""


class RequestError(ExchangeError):
    """The exchange request is missing required fields or is malformed."""


class PolicyError(ExchangeError):
    """A client delegation policy is missing or inconsistent."""


class TokenRejected(ExchangeError):
    """A presented token did not pass validation."""


class UnknownClient(ExchangeError):
    """The caller does not have a delegation policy."""


class ReplayDetected(ExchangeError):
    """The request identifier has already been consumed."""
