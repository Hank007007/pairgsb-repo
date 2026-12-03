"""Server-side counter scripts and the helper that invokes them."""

from . import keyspace
from .wire import reader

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


class ScriptRunner:
    """Runs the fixed server-side scripts against the shared store."""

    def __init__(self, pool):
        self.pool = pool

    def _send_inline(self, text):
        connection = self.pool.acquire()
        try:
            connection.send(text.encode("utf-8") + b"\r\n")
            reply = connection.read_reply()
        finally:
            self.pool.release(connection)

        if isinstance(reply, reader.ServerError):
            raise ScriptError(reply.code)
        return reply

    def run_counter(self, tenant, script_name, key, *args):
        """Run a counter script for ``key`` inside ``tenant``."""
        try:
            script = SCRIPTS[script_name]
        except KeyError:
            raise ScriptError("unknown script") from None

        command = "EVAL %s 1 %s %s" % (script, key, " ".join(args))
        return self._send_inline(command)
