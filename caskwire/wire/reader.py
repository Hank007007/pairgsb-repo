"""Incremental parsing of RESP replies."""

import socket

MAX_BULK_LENGTH = 512 * 1024 * 1024
MAX_ARRAY_LENGTH = 1024 * 1024


class ProtocolError(Exception):
    """The byte stream does not conform to the reply grammar."""

    code = "PROTOCOL"


class ServerError:
    """An error reply returned by the server."""

    __slots__ = ("message",)

    def __init__(self, message):
        self.message = message

    @property
    def code(self):
        return self.message.split(" ", 1)[0]

    def __str__(self):
        return self.message

    def __repr__(self):
        return "ServerError(%r)" % (self.message,)


class ReplyReader:
    """Reads complete replies from a connected socket."""

    def __init__(self, sock):
        self._sock = sock
        self._buffer = b""
        self._broken = False

    @property
    def broken(self):
        """True once the stream has produced a protocol failure."""
        return self._broken

    # -- byte plumbing ---------------------------------------------------

    def _fill(self):
        try:
            chunk = self._sock.recv(65536)
        except socket.timeout as exc:
            raise ProtocolError("timed out waiting for reply") from exc
        except OSError as exc:
            raise ProtocolError("connection closed while reading") from exc
        if not chunk:
            raise ProtocolError("unexpected end of stream")
        self._buffer += chunk

    def _read_line(self):
        while b"\r\n" not in self._buffer:
            self._fill()
        line, self._buffer = self._buffer.split(b"\r\n", 1)
        return line

    def _read_exact(self, count):
        while len(self._buffer) < count:
            self._fill()
        data = self._buffer[:count]
        self._buffer = self._buffer[count:]
        return data

    # -- reply grammar ---------------------------------------------------

    @staticmethod
    def _parse_length(raw):
        try:
            return int(raw)
        except (TypeError, ValueError):
            raise ProtocolError("invalid length field") from None

    def _read_bulk(self, raw_length):
        length = self._parse_length(raw_length)
        if length == -1:
            return None
        if length < -1:
            raise ProtocolError("negative bulk length")
        if length > MAX_BULK_LENGTH:
            raise ProtocolError("bulk length exceeds limit")
        payload = self._read_exact(length + 2)
        if payload[-2:] != b"\r\n":
            raise ProtocolError("bulk string not terminated")
        return payload[:-2]

    def _read_array(self, raw_length):
        length = self._parse_length(raw_length)
        if length == -1:
            return None
        if length < -1:
            raise ProtocolError("negative array length")
        if length > MAX_ARRAY_LENGTH:
            raise ProtocolError("array length exceeds limit")
        return [self.read_reply() for _ in range(length)]

    def read_reply(self):
        """Read one complete reply, invalidating the reader on failure."""
        try:
            return self._read_reply()
        except ProtocolError:
            self._broken = True
            raise

    def _read_reply(self):
        line = self._read_line()
        if not line:
            raise ProtocolError("empty reply line")

        kind = line[:1]
        body = line[1:]

        if kind == b"+":
            return body.decode("utf-8", "replace")
        if kind == b"-":
            return ServerError(body.decode("utf-8", "replace"))
        if kind == b":":
            try:
                return int(body)
            except ValueError:
                raise ProtocolError("invalid integer reply") from None
        if kind == b"$":
            return self._read_bulk(body)
        if kind == b"*":
            return self._read_array(body)

        raise ProtocolError("unknown reply prefix")
