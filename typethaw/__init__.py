"""typethaw: decode internal event-bus frames into records.

Public entry point is :class:`typethaw.intake.Intake`; the wire format is
documented in ``docs/frame-format.md`` and the limits in ``docs/limits.md``.
"""

from .budget import Budget
from .codecs import Codec, register, resolve
from .errors import (
    CodecNotFound,
    DuplicateCodec,
    FrameTooLarge,
    LimitExceeded,
    PayloadError,
    TruncatedFrame,
    TypethawError,
    VarintError,
)
from .framing import read_frame, read_varint, read_varint_from_bytes
from .intake import Intake, IntakeConfig
from .record import Record, parse_record

__all__ = [
    "Budget",
    "Codec",
    "CodecNotFound",
    "DuplicateCodec",
    "FrameTooLarge",
    "Intake",
    "IntakeConfig",
    "LimitExceeded",
    "PayloadError",
    "Record",
    "TruncatedFrame",
    "TypethawError",
    "VarintError",
    "parse_record",
    "read_frame",
    "read_varint",
    "read_varint_from_bytes",
    "register",
    "resolve",
]
