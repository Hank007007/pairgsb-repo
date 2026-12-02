"""Error types raised by typethaw.

The classes in this module are part of the public contract: callers catch them
to distinguish malformed input from configuration problems.
"""


class TypethawError(Exception):
    """Base class for every error raised by typethaw."""


class TruncatedFrame(TypethawError):
    """The byte stream ended in the middle of a frame or varint."""


class VarintError(TypethawError):
    """A varint did not satisfy the encoding rules."""


class FrameTooLarge(TypethawError):
    """A frame exceeds the configured maximum frame size."""


class LimitExceeded(TypethawError):
    """A depth, element, or decompression-ratio limit was exceeded."""


class CodecNotFound(TypethawError):
    """No codec is registered for a type tag."""


class PayloadError(TypethawError):
    """A payload is structurally invalid for its codec."""


class DuplicateCodec(TypethawError):
    """Registration would replace an existing codec."""
