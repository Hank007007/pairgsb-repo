"""Server-side counter scripts and the helper that invokes them."""

from . import keyspace
from .wire import encode, reader

SCRIPTS = {
    # Increment a counter and refresh its TTL.
    "counter_bump": (
        "redis.call('EXPIRE',KEYS[1],ARGV[1]);"
        "return(redis.call('INCR',KEYS[1]))"
    ),
    # Increment a counter and report the window it belongs to.
    "counter_bump_window": (
        "local n=redis.call('INCR',KEYS[1]);"
        "local t=redis.call('TTL',KEYS[1]);"
        "return{n,t,ARGV[1]}"
    ),
}


class ScriptError(Exception):
    """A scripted operation could not be completed."""

    def __init__(self, code):
        super().__init__(code)
        self.code = code


class ScriptRunner:
    """Runs the fixed server-side scripts against the shared store."""

    def __init__(self, pool):
        self.pool = pool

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
            raise ScriptError(reply.code)
        return reply

    def run_counter(self, tenant, script_name, key, *args):
        """Run a counter script for ``key`` inside ``tenant``."""
        try:
            script = SCRIPTS[script_name]
        except KeyError:
            raise ScriptError("UNKNOWN_SCRIPT") from None

        if not keyspace.validate_tenant(tenant):
            raise ScriptError("INVALID_TENANT")
        qualified = keyspace.Qualify(tenant, key)
        return self._roundtrip("EVAL", script, 1, qualified, *args)
