"""Error types shared by the cache facade and the wire layer."""


class CacheError(Exception):
    """Raised to callers when a cache operation cannot be completed."""

    def __init__(self, code):
        super().__init__(code)
        self.code = code
