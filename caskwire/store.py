"""Command helpers built on top of the connection pool."""

from . import keyspace
from .wire import encode, reader


class StoreError(Exception):
    """A command could not be completed against the shared store."""

    def __init__(self, code):
        super().__init__(code)
        self.code = code


DEFAULT_SCAN_COUNT = 128


class Store:
    """Thin command layer: qualifies keys, frames commands, reads replies."""

    def __init__(self, pool):
        self.pool = pool

    # -- connection handling --------------------------------------------

    def _roundtrip(self, *args):
        payload = encode.encode_command(*args)
        connection = self.pool.acquire()
        complete = False
        try:
            connection.send(payload)
            reply = connection.read_reply()
            complete = True
        except reader.ProtocolError:
            connection.close()
            raise
        except OSError:
            connection.close()
            raise
        finally:
            if complete:
                self.pool.release(connection)

        if isinstance(reply, reader.ServerError):
            raise StoreError(reply.code)
        return reply

    @staticmethod
    def _validate_tenant(tenant):
        if not keyspace.validate_tenant(tenant):
            raise StoreError("INVALID_TENANT")

    # -- commands ---------------------------------------------------------

    def get(self, tenant, key):
        self._validate_tenant(tenant)
        return self._roundtrip("GET", keyspace.Qualify(tenant, key))

    def set(self, tenant, key, value):
        self._validate_tenant(tenant)
        return self._roundtrip("SET", keyspace.Qualify(tenant, key), value)

    def mget(self, tenant, keys):
        self._validate_tenant(tenant)
        keys = list(keys)
        if not keys:
            return []
        qualified = [keyspace.Qualify(tenant, key) for key in keys]
        return self._roundtrip("MGET", *qualified)

    def delete(self, tenant, key):
        self._validate_tenant(tenant)
        return self._roundtrip("DEL", keyspace.Qualify(tenant, key))

    def delete_many(self, tenant, keys):
        self._validate_tenant(tenant)
        keys = list(keys)
        if not keys:
            return 0
        qualified = [keyspace.Qualify(tenant, key) for key in keys]
        return self._roundtrip("DEL", *qualified)

    def scan(self, tenant, pattern, cursor=0, count=DEFAULT_SCAN_COUNT):
        self._validate_tenant(tenant)
        qualified = keyspace.qualify_pattern(tenant, pattern)
        reply = self._roundtrip("SCAN", cursor, "MATCH", qualified, "COUNT", count)
        if not isinstance(reply, list) or len(reply) != 2:
            raise StoreError("PROTOCOL")
        next_cursor, keys = reply
        if isinstance(next_cursor, bytes):
            next_cursor = next_cursor.decode("ascii", "replace")
        try:
            next_cursor = int(next_cursor)
        except (TypeError, ValueError):
            raise StoreError("PROTOCOL") from None
        return next_cursor, list(keys or [])
