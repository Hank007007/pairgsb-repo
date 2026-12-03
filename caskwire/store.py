"""Command helpers built on top of the connection pool."""

from . import keyspace
from .wire import encode, reader


class StoreError(Exception):
    """A command could not be completed against the shared store."""


DEFAULT_SCAN_COUNT = 128


class Store:
    """Thin command layer: qualifies keys, frames commands, reads replies."""

    def __init__(self, pool):
        self.pool = pool

    # -- connection handling --------------------------------------------

    def _roundtrip(self, *args):
        connection = self.pool.acquire()
        try:
            connection.send(encode.encode_command(*args))
            reply = connection.read_reply()
        finally:
            self.pool.release(connection)

        if isinstance(reply, reader.ServerError):
            raise StoreError(str(reply))
        return reply

    # -- commands ---------------------------------------------------------

    def get(self, tenant, key):
        return self._roundtrip("GET", keyspace.Qualify(tenant, key))

    def set(self, tenant, key, value):
        return self._roundtrip("SET", keyspace.Qualify(tenant, key), value)

    def mget(self, tenant, keys):
        qualified = [keyspace.Qualify(tenant, key) for key in keys]
        return self._roundtrip("MGET", *qualified)

    def delete(self, tenant, key):
        return self._roundtrip("DEL", keyspace.Qualify(tenant, key))

    def delete_many(self, tenant, keys):
        return self._roundtrip("DEL", *keys)

    def scan(self, tenant, pattern, cursor=0, count=DEFAULT_SCAN_COUNT):
        reply = self._roundtrip("SCAN", cursor, "MATCH", pattern, "COUNT", count)
        if not isinstance(reply, list) or len(reply) != 2:
            raise StoreError("unexpected SCAN reply")
        next_cursor, keys = reply
        if isinstance(next_cursor, bytes):
            next_cursor = next_cursor.decode("ascii", "replace")
        return int(next_cursor), list(keys or [])
