"""Flat-file credential store."""

from __future__ import annotations

import os
from dataclasses import replace
from typing import Dict, Iterator, Optional, Tuple

from .records import PasswordRecord, decode, encode


class CredentialStore:
    """A line-oriented ``username:record`` text file.

    The file is read fully into memory on construction.  ``load`` / ``save``
    operate on the in-process cache and mirror it to disk.
    """

    def __init__(self, path: str):
        self.path = path
        self._cache: Dict[str, str] = {}
        self._read()

    def _read(self) -> None:
        if not os.path.exists(self.path):
            return
        with open(self.path, "r", encoding="utf-8") as handle:
            for raw in handle:
                line = raw.rstrip("\n")
                if not line or ":" not in line:
                    continue
                username, _, encoded = line.partition(":")
                self._cache[username] = encoded

    def __iter__(self) -> Iterator[Tuple[str, str]]:
        return iter(sorted(self._cache.items()))

    def usernames(self):
        return sorted(self._cache)

    def load(self, username: str) -> Optional[PasswordRecord]:
        encoded = self._cache.get(username)
        if encoded is None:
            return None
        return decode(encoded)

    def raw(self, username: str) -> Optional[str]:
        return self._cache.get(username)

    def save(self, username: str, record: PasswordRecord) -> None:
        previous = self._cache.get(username)
        if previous is not None:
            old = decode(previous)
            if old is not None:
                record = replace(record, salt=old.salt)
        encoded = encode(record)
        contents = dict(self._cache)
        contents[username] = encoded
        with open(self.path, "w", encoding="utf-8") as handle:
            for name in sorted(contents):
                handle.write(f"{name}:{contents[name]}\n")
