"""A small pool of reusable server connections."""

import socket
import threading

from .reader import ReplyReader


class RedisConnection:
    """One socket plus its reply reader."""

    def __init__(self, sock):
        self.sock = sock
        self.reader = ReplyReader(sock)

    def send(self, payload):
        self.sock.sendall(payload)

    def read_reply(self):
        return self.reader.read_reply()

    def is_usable(self):
        return not self.reader.broken

    def close(self):
        try:
            self.sock.close()
        except OSError:
            pass


class ConnectionPool:
    """Hands out connections and takes them back when a call is done."""

    def __init__(self, host="127.0.0.1", port=6379, max_size=8, timeout=5.0):
        self.host = host
        self.port = port
        self.max_size = max_size
        self.timeout = timeout
        self._idle = []
        self._lock = threading.Lock()

    def _connect(self):
        sock = socket.create_connection((self.host, self.port), self.timeout)
        sock.settimeout(self.timeout)
        return RedisConnection(sock)

    def acquire(self):
        with self._lock:
            if self._idle:
                return self._idle.pop()
        return self._connect()

    def release(self, connection):
        with self._lock:
            is_usable = getattr(connection, "is_usable", None)
            usable = is_usable is None or is_usable()
            if usable and len(self._idle) < self.max_size:
                self._idle.append(connection)
                return
        connection.close()

    def close(self):
        with self._lock:
            idle, self._idle = self._idle, []
        for connection in idle:
            connection.close()
