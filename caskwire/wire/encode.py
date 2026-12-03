"""Encoding of commands for the RESP wire protocol."""

CRLF = b"\r\n"


def _as_bytes(value):
    if isinstance(value, bytes):
        return value
    if isinstance(value, bytearray):
        return bytes(value)
    return str(value).encode("utf-8")


def encode_bulk(value):
    """Encode one value as a RESP bulk string."""
    data = _as_bytes(value)
    return b"$" + str(len(data)).encode("ascii") + CRLF + data + CRLF


def encode_command(*args):
    """Encode a command for transmission to the server.

    Values that contain a space are framed as a RESP array; everything else
    is joined into a single request line.
    """
    if not args:
        raise ValueError("encode_command() requires at least one argument")

    values = [_as_bytes(arg) for arg in args]

    if any(b" " in value for value in values):
        chunks = [b"*" + str(len(values)).encode("ascii") + CRLF]
        for value in values:
            chunks.append(b"$" + str(len(value)).encode("ascii") + CRLF)
            chunks.append(value)
            chunks.append(CRLF)
        return b"".join(chunks)

    return b" ".join(values) + CRLF
