"""Intake: configuration, frame reading, and record delivery."""

from __future__ import annotations

from dataclasses import dataclass
from typing import BinaryIO, Callable

from . import codecs
from .budget import Budget
from .framing import read_frame


@dataclass
class IntakeConfig:
    """Run-time limits and delivery settings for one intake."""

    max_frame_bytes: int = 1_048_576
    max_depth: int = 32
    max_elements: int = 100_000
    max_decompress_ratio: int = 100


class Intake:
    """Reads frames from a stream, decodes them, and delivers records."""

    def __init__(
        self,
        config: IntakeConfig | None = None,
        sink: Callable[[object], None] | None = None,
    ) -> None:
        self.config = config or IntakeConfig()
        self.sink = sink
        self.frames = 0
        self.records = 0

    def new_budget(self) -> Budget:
        """Create the single budget used for one frame."""
        return Budget(
            max_depth=self.config.max_depth,
            max_elements=self.config.max_elements,
            max_decompress_ratio=self.config.max_decompress_ratio,
        )

    def decode(self, stream: BinaryIO, max_frame_bytes: int) -> int:
        """Decode every frame in ``stream``; return the number of records.

        Decoded values are passed to ``sink`` when one is configured.
        """
        while True:
            frame = read_frame(stream)
            if frame is None:
                return self.records
            tag, payload = frame
            self.process(tag, payload)

    def process(self, tag: bytes, payload: bytes) -> object:
        """Decode one already-framed payload and deliver the result."""
        codec = codecs.resolve(tag)
        budget = self.new_budget()
        budget.enter()
        try:
            value = codec.decode(payload, budget)
        finally:
            budget.leave()
        self.frames += 1
        self.records += 1
        if self.sink is not None:
            self.sink(value)
        return value

    def run(self, stream: BinaryIO) -> int:
        """Decode ``stream`` using the configured frame-size limit."""
        return self.decode(stream, self.config.max_frame_bytes)
