"""Rewrite-result cache.

Entries are keyed by the normalised statement text so that repeated executions
of the same statement can skip parsing and rewriting.
"""

from __future__ import annotations

import re

_WS_RE = re.compile(r"\s+")


def normalize(sql: str) -> str:
    """Collapse whitespace so formatting differences share an entry."""
    return _WS_RE.sub(" ", sql.strip())


class RewriteCache:
    def __init__(self):
        self._entries = {}

    def key(self, sql: str, session=None, policy=None) -> str:
        return normalize(sql)

    def get(self, key: str):
        return self._entries.get(key)

    def put(self, key: str, result) -> None:
        self._entries[key] = result

    def clear(self) -> None:
        self._entries.clear()

    def __len__(self) -> int:
        return len(self._entries)
