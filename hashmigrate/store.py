"""Flat-file credential store."""

from __future__ import annotations

import os
import tempfile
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
        encoded = encode(record)
        contents = dict(self._cache)
        contents[username] = encoded
        directory = os.path.dirname(os.path.abspath(self.path))
        fd, tmp_path = tempfile.mkstemp(
            prefix=".records-", suffix=".tmp", dir=directory
        )
        try:
            with os.fdopen(fd, "w", encoding="utf-8", newline="\n") as handle:
                for name in sorted(contents):
                    handle.write(f"{name}:{contents[name]}\n")
                handle.flush()
                os.fsync(handle.fileno())
            os.replace(tmp_path, self.path)
        except BaseException:
            try:
                os.unlink(tmp_path)
            except FileNotFoundError:
                pass
            raise
        self._cache = contents
