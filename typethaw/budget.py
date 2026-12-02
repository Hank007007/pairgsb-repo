"""Budget accounting for a single frame parse.

A ``Budget`` is created once per frame by the intake layer and threaded through
record parsing. Depth, element count, and decompression allowance all live on
this one object.
"""

from __future__ import annotations

from .errors import LimitExceeded


class Budget:
    """Mutable accounting for one frame.

    ``depth`` is the depth the current record sits at; the top-level record is
    at depth 1. ``elements`` counts every field parsed so far in the frame.
    """

    __slots__ = ("max_depth", "max_elements", "max_decompress_ratio",
                 "depth", "elements")

    def __init__(
        self,
        max_depth: int = 32,
        max_elements: int = 100_000,
        max_decompress_ratio: int = 100,
    ) -> None:
        if max_depth < 0:
            raise ValueError("max_depth must be non-negative")
        if max_elements < 0:
            raise ValueError("max_elements must be non-negative")
        if max_decompress_ratio < 1:
            raise ValueError("max_decompress_ratio must be at least 1")
        self.max_depth = max_depth
        self.max_elements = max_elements
        self.max_decompress_ratio = max_decompress_ratio
        self.depth = 0
        self.elements = 0

    def enter(self) -> None:
        """Record that parsing has entered one more level of nesting."""
        self.depth += 1
        if self.depth > self.max_depth:
            raise LimitExceeded(
                f"depth {self.depth} exceeds max_depth {self.max_depth}"
            )

    def leave(self) -> None:
        """Record that parsing has left one level of nesting."""
        if self.depth == 0:
            raise RuntimeError("unbalanced budget depth")
        self.depth -= 1

    def count_element(self) -> None:
        """Account for one field parsed anywhere in the frame."""
        self.elements += 1
        if self.elements > self.max_elements:
            raise LimitExceeded(
                f"element count {self.elements} exceeds "
                f"max_elements {self.max_elements}"
            )

    def check_decompress_ratio(self, compressed: int, decompressed: int) -> None:
        """Enforce the expansion limit for one compressed block."""
        if compressed < 0 or decompressed < 0:
            raise ValueError("sizes must be non-negative")
        if compressed == 0:
            if decompressed > 0:
                raise LimitExceeded(
                    "non-empty decompressed block has empty compressed form"
                )
            return
        ratio = decompressed / compressed
        if ratio > self.max_decompress_ratio:
            raise LimitExceeded(
                f"decompression ratio {ratio:.2f} exceeds "
                f"max_decompress_ratio {self.max_decompress_ratio}"
            )
